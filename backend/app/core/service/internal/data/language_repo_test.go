package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	dictV1 "go-wind-oa/api/gen/go/dict/service/v1"
	"go-wind-oa/app/core/service/internal/data/ent/language"
	oaViewer "go-wind-oa/pkg/entgo/viewer"
)

func TestLanguageRepo_CreateWithNilNativeName(t *testing.T) {
	ec := newPagingTestClient(t)
	ctx := oaViewer.NewSystemViewerContext(context.Background())
	repo := &LanguageRepo{
		entClient: ec,
		log:       newPagingTestLogger(),
	}

	err := repo.Create(ctx, &dictV1.CreateLanguageRequest{
		Data: &dictV1.Language{
			LanguageName: trans.Ptr("Test Language"),
			LanguageCode: trans.Ptr("xx-XX"),
			NativeName:   nil,
			IsEnabled:    trans.Ptr(true),
		},
	})
	require.NoError(t, err)

	row, err := ec.Client().Language.Query().
		Where(language.LanguageCodeEQ("xx-XX")).
		Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, "Test Language", *row.LanguageName)
	assert.Nil(t, row.NativeName)
}
