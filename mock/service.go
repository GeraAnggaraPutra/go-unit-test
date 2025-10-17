package mock

import "context"

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ReadDetailUserSvc(
	ctx context.Context,
	id int,
) (data User, err error) {
	data, err = s.repo.ReadDetailUserQry(ctx, id)
	if err != nil {
		return
	}

	return
}
