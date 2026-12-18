package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
)

const MaxForumTags = 20

var ErrTooManyTags = errors.New("too many forum tags")

type TooManyTagsError struct {
	Needed int
	Limit  int
	Extra  []string
}

func (e *TooManyTagsError) Error() string {
	return fmt.Sprintf("%v: the forum would need %d tags and holds at most %d; remove by hand: %s",
		ErrTooManyTags, e.Needed, e.Limit, strings.Join(e.Extra, ", "))
}

func (e *TooManyTagsError) Unwrap() error { return ErrTooManyTags }

type TagSyncReport struct {
	Created []string
	Extra   []string
	Wanted  int
}

type SyncTags struct {
	forum TagForum
	names TagNames
	emoji TagEmoji
}

func NewSyncTags(forum TagForum, names TagNames, emoji TagEmoji) *SyncTags {
	return &SyncTags{forum: forum, names: names, emoji: emoji}
}

func (s *SyncTags) Run(ctx context.Context) (TagSyncReport, error) {
	current, err := s.forum.Tags(ctx)
	if err != nil {
		return TagSyncReport{}, fmt.Errorf("read forum tags: %w", err)
	}
	wanted := s.names.Tags(s.emoji)
	report := TagSyncReport{Wanted: len(wanted)}
	var create, fill []ForumTag
	for _, tag := range wanted {
		found := slices.IndexFunc(current, func(have ForumTag) bool { return have.Name == tag.Name })
		switch {
		case found < 0:
			create = append(create, tag)
			report.Created = append(report.Created, tag.Name)
		case !current[found].HasEmoji:
			fill = append(fill, tag)
		}
	}
	for _, have := range current {
		if !slices.ContainsFunc(wanted, func(tag ForumTag) bool { return tag.Name == have.Name }) {
			report.Extra = append(report.Extra, have.Name)
		}
	}
	if needed := len(current) + len(create); needed > MaxForumTags {
		return TagSyncReport{}, &TooManyTagsError{Needed: needed, Limit: MaxForumTags, Extra: report.Extra}
	}
	if len(create) > 0 {
		if err := s.forum.AddTags(ctx, create); err != nil {
			return TagSyncReport{}, fmt.Errorf("add %d forum tags: %w", len(create), err)
		}
	}
	if len(fill) > 0 {
		if err := s.forum.SetEmoji(ctx, fill); err != nil {
			return TagSyncReport{}, fmt.Errorf("set the emoji of %d forum tags: %w", len(fill), err)
		}
	}
	return report, nil
}
