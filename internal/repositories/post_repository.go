package repositories

import (
    "context"
    "go_service/internal/models"

    "gorm.io/gorm"
)

type IPostRepository interface {
    CreateWithLogTx(ctx context.Context, tx *gorm.DB, post *models.Post, log *models.ActivityLog) error
    Create(ctx context.Context, post *models.Post) error
    Update(ctx context.Context, post *models.Post) error
    GetByID(ctx context.Context, id int) (*models.Post, error)
    SearchByTag(ctx context.Context, tag string) ([]models.Post, error)
}

type PostRepository struct {
	DB *gorm.DB
}

func NewPostRepository(db *gorm.DB) *PostRepository {
	return &PostRepository{DB: db}
}

func (r *PostRepository) CreateWithLogTx(ctx context.Context, tx *gorm.DB, post *models.Post, log *models.ActivityLog) error {
	if err := tx.WithContext(ctx).Create(post).Error; err != nil {
		return err
	}
	log.PostID = post.ID
	if err := tx.WithContext(ctx).Create(log).Error; err != nil {
		return err
	}
	return nil
}

func (r *PostRepository) Create(ctx context.Context, post *models.Post) error {
	return r.DB.WithContext(ctx).Create(post).Error
}

func (r *PostRepository) Update(ctx context.Context, post *models.Post) error {
	return r.DB.WithContext(ctx).Model(&models.Post{}).Where("id = ?", post.ID).Updates(map[string]any{
		"title":   post.Title,
		"content": post.Content,
		"tags":    post.Tags,
	}).Error
}

func (r *PostRepository) GetByID(ctx context.Context, id int) (*models.Post, error) {
	var p models.Post
	if err := r.DB.WithContext(ctx).First(&p, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PostRepository) SearchByTag(ctx context.Context, tag string) ([]models.Post, error) {
	var posts []models.Post
	// Use @> or = ANY depending on preference; here we use the array containment operator
	// ARRAY[tag] <@ tags or tags @> ARRAY[tag]
	if err := r.DB.WithContext(ctx).Where("tags @> ARRAY[?]::text[]", tag).Order("created_at DESC").Find(&posts).Error; err != nil {
		return nil, err
	}
	return posts, nil
}


