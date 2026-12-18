package app

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"vacant/internal/domain"
)

type Extractor func(raw RawJob) (Candidate, error)

type SourceReport struct {
	Source     string
	Fetched    int
	Published  int
	Duplicates int
	Rejected   int
	Failed     int
	Err        error

	PublishFailed int
	PublishErr    error
}

type CollectReport struct {
	Sources []SourceReport
}

type CollectJobs struct {
	sources    []JobSource
	extract    Extractor
	policy     domain.LanguagePolicy
	repository JobRepository
	publish    *PublishJob
}

func NewCollectJobs(
	sources []JobSource,
	extract Extractor,
	policy domain.LanguagePolicy,
	repository JobRepository,
	publish *PublishJob,
) *CollectJobs {
	return &CollectJobs{
		sources:    sources,
		extract:    extract,
		policy:     policy,
		repository: repository,
		publish:    publish,
	}
}

type queuedJob struct {
	source     int
	url        string
	job        domain.Job
	evaluation domain.LanguageEvaluation
}

func (c *CollectJobs) Run(ctx context.Context) (CollectReport, error) {
	var report CollectReport
	var queue []queuedJob
	seen := map[domain.Fingerprint]bool{}
	for _, source := range c.sources {
		if err := ctx.Err(); err != nil {
			return report, fmt.Errorf("collect jobs: %w", err)
		}
		sourceReport, queued := c.collect(ctx, source, seen)
		for i := range queued {
			queued[i].source = len(report.Sources)
		}
		queue = append(queue, queued...)
		report.Sources = append(report.Sources, sourceReport)
	}
	if err := c.publishInOrder(ctx, &report, queue); err != nil {
		return report, err
	}
	return report, nil
}

func salaryRank(kind domain.SalaryKind) int {
	switch kind {
	case domain.SalaryFixed:
		return 0
	case domain.SalaryRange:
		return 1
	default:
		return 2
	}
}

func (c *CollectJobs) publishInOrder(ctx context.Context, report *CollectReport, queue []queuedJob) error {
	slices.SortStableFunc(queue, func(a, b queuedJob) int {
		return salaryRank(a.job.Salary().Kind()) - salaryRank(b.job.Salary().Kind())
	})
	publishFailures := make([][]error, len(report.Sources))
	for _, queued := range queue {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("collect jobs: %w", err)
		}
		sourceReport := &report.Sources[queued.source]
		if err := c.publish.Run(ctx, queued.job, queued.evaluation); err != nil {
			sourceReport.PublishFailed++
			publishFailures[queued.source] = append(
				publishFailures[queued.source], fmt.Errorf("publish %s: %w", queued.url, err))
			continue
		}
		sourceReport.Published++
	}
	for i, failures := range publishFailures {
		report.Sources[i].PublishErr = errors.Join(failures...)
	}
	return nil
}

type outcome int

const (
	outcomeQueued outcome = iota
	outcomeDuplicate
	outcomeRejected
	outcomeFailed
)

func (c *CollectJobs) collect(
	ctx context.Context, source JobSource, seen map[domain.Fingerprint]bool,
) (SourceReport, []queuedJob) {
	report := SourceReport{Source: source.Name()}
	raws, err := source.Fetch(ctx)
	if err != nil {
		report.Err = fmt.Errorf("fetch %s: %w", report.Source, err)
		return report, nil
	}
	report.Fetched = len(raws)
	var failures []error
	var queued []queuedJob
	for _, raw := range raws {
		result, next, err := c.process(ctx, raw, seen)
		switch result {
		case outcomeQueued:
			queued = append(queued, next)
		case outcomeDuplicate:
			report.Duplicates++
		case outcomeRejected:
			report.Rejected++
		case outcomeFailed:
			report.Failed++
			failures = append(failures, err)
		}
	}
	report.Err = errors.Join(failures...)
	return report, queued
}

func (c *CollectJobs) process(
	ctx context.Context, raw RawJob, seen map[domain.Fingerprint]bool,
) (outcome, queuedJob, error) {
	candidate, err := c.extract(raw)
	if err != nil {
		return outcomeFailed, queuedJob{}, fmt.Errorf("extract %s: %w", raw.SourceURL, err)
	}
	job, err := domain.NewJob(candidate.JobCandidate)
	if err != nil {
		var invalid *domain.JobError
		if !errors.As(err, &invalid) {
			return outcomeFailed, queuedJob{}, fmt.Errorf("build job %s: %w", raw.SourceURL, err)
		}
		result, rejectErr := c.reject(ctx, raw, invalid.Reason)
		return result, queuedJob{}, rejectErr
	}
	evaluation := c.policy.Evaluate(job.Area(), job.StackLanguages(), candidate.Frameworks)
	if evaluation.Rejected() {
		result, rejectErr := c.reject(ctx, raw, evaluation.Reason)
		return result, queuedJob{}, rejectErr
	}
	if seen[job.Fingerprint()] {
		return outcomeDuplicate, queuedJob{}, nil
	}
	published, err := c.repository.IsPublished(ctx, job.Fingerprint())
	if err != nil {
		return outcomeFailed, queuedJob{}, fmt.Errorf("check %s: %w", raw.SourceURL, err)
	}
	if published {
		return outcomeDuplicate, queuedJob{}, nil
	}
	seen[job.Fingerprint()] = true
	return outcomeQueued, queuedJob{url: raw.SourceURL, job: job, evaluation: evaluation}, nil
}

func (c *CollectJobs) reject(ctx context.Context, raw RawJob, reason domain.RejectionReason) (outcome, error) {
	if err := c.repository.SaveRejection(ctx, raw, reason); err != nil {
		return outcomeFailed, fmt.Errorf("record rejection of %s: %w", raw.SourceURL, err)
	}
	return outcomeRejected, nil
}
