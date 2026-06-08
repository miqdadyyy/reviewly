package implementation

import (
	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/pubsub"
	settingrp "github.com/miqdadyyy/reviewly/internal/repository/setting"
	reviewsv "github.com/miqdadyyy/reviewly/internal/services/review"
)

type ReviewMethodServiceFactory struct {
	reviewMethodMap map[constant.ReviewMethod]reviewsv.IReviewMethodService
	pubSubClient    pubsub.IPubSub
}

func (f *ReviewMethodServiceFactory) ForMethod(
	method constant.ReviewMethod,
) reviewsv.IReviewMethodService {
	return f.reviewMethodMap[method]
}

func NewReviewMethodFactory(
	pubSubClient pubsub.IPubSub,
	settingRepository settingrp.ISettingRepository,
) reviewsv.IReviewMethodServiceFactory {
	reviewMethodMap := map[constant.ReviewMethod]reviewsv.IReviewMethodService{
		constant.ReviewMethodDependencyAware: NewDependencyAwareReviewMethodService(
			settingRepository,
		),
		constant.ReviewMethodSemanticChunk: NewSemanticChunkReviewMethodService(
			settingRepository,
		),
		constant.ReviewMethodFileByFile: NewFileByFileReviewMethodService(settingRepository),
		constant.ReviewMethodDiffOnly:   NewDiffOnlyReviewMethodService(settingRepository),
		constant.ReviewMethodTwoPass:    NewTwoPassReviewMethodService(settingRepository),
	}

	return &ReviewMethodServiceFactory{
		reviewMethodMap: reviewMethodMap,
		pubSubClient:    pubSubClient,
	}
}
