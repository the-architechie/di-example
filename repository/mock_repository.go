package repository

type MockRepository struct{}

func NewMockRepository() *MockRepository {
	return &MockRepository{}
}

func (r *MockRepository) FindUser(id int) string {
	return "fake-user"
}
