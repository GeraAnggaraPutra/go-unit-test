package mock

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReadDetailUserSvc(t *testing.T) {
	mockRepo := new(MockRepository)
	service := NewService(mockRepo)

	tests := []struct {
		name       string
		inputID    int
		mockReturn User
		mockError  error
		wantName   string
		wantErr    bool
	}{
		{
			name:       "Success - User Found",
			inputID:    1,
			mockReturn: User{ID: 1, Name: "John Doe"},
			mockError:  nil,
			wantName:   "John Doe",
			wantErr:    false,
		},
		{
			name:       "Error - User Not Found",
			inputID:    2,
			mockReturn: User{},
			mockError:  errors.New("not found"),
			wantName:   "",
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo.ExpectedCalls = nil // reset mock per test
			mockRepo.On("ReadDetailUserQry", context.Background(), tt.inputID).Return(tt.mockReturn, tt.mockError)

			result, err := service.ReadDetailUserSvc(context.Background(), tt.inputID)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Empty(t, result.Name)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.wantName, result.Name)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}
