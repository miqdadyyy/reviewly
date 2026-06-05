package review

import "github.com/miqdadyyy/reviewly/internal/constant"

var ReviewServiceMap map[constant.ReviewMethod]IReviewMethodService

func GetReviewService(method constant.ReviewMethod) IReviewMethodService {
	return ReviewServiceMap[method]
}

// TODO: Put dependency here
func NewReviewServiceFactory() {
	if ReviewServiceMap == nil {

	}
}
