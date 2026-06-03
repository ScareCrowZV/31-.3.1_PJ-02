package mongo

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"GoNews/pkg/models"
)

type Store struct {
	client    *mongo.Client
	database  *mongo.Database
	postsColl *mongo.Collection
}

func New(uri, dbName string) (*Store, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}

	if err = client.Ping(ctx, nil); err != nil {
		return nil, err
	}

	db := client.Database(dbName)
	s := Store{
		client:    client,
		database:  db,
		postsColl: db.Collection("posts"),
	}
	return &s, nil
}

func (s *Store) Posts() ([]models.Post, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cursor, err := s.postsColl.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var posts []models.Post
	for cursor.Next(ctx) {
		var p mongoPost
		if err := cursor.Decode(&p); err != nil {
			return nil, err
		}
		posts = append(posts, models.Post{
			ID:        p.ID,
			Title:     p.Title,
			Content:   p.Content,
			AuthorID:  p.AuthorID,
			CreatedAt: p.CreatedAt,
			UpdatedAt: p.UpdatedAt,
		})
	}
	return posts, cursor.Err()
}

func (s *Store) AddPost(post models.Post) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	now := time.Now()

	var lastPost mongoPost
	err := s.postsColl.FindOne(ctx, bson.M{}, options.FindOne().SetSort(bson.M{"id": -1})).Decode(&lastPost)

	var nextID int
	if err == mongo.ErrNoDocuments {
		nextID = 1
	} else if err != nil {
		return err
	} else {
		nextID = lastPost.ID + 1
	}

	mPost := mongoPost{
		ID:        nextID,
		Title:     post.Title,
		Content:   post.Content,
		AuthorID:  post.AuthorID,
		CreatedAt: now,
		UpdatedAt: now,
	}

	_, err = s.postsColl.InsertOne(ctx, mPost)
	return err
}

func (s *Store) UpdatePost(post models.Post) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := s.postsColl.UpdateOne(
		ctx,
		bson.M{"id": post.ID},
		bson.M{
			"$set": bson.M{
				"title":      post.Title,
				"content":    post.Content,
				"updated_at": time.Now(),
			},
		},
	)
	return err
}

func (s *Store) DeletePost(post models.Post) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := s.postsColl.DeleteOne(ctx, bson.M{"id": post.ID})
	return err
}

func (s *Store) Close(ctx context.Context) error {
	return s.client.Disconnect(ctx)
}

type mongoPost struct {
	ID        int       `bson:"id"`
	Title     string    `bson:"title"`
	Content   string    `bson:"content"`
	AuthorID  int       `bson:"author_id"`
	CreatedAt time.Time `bson:"created_at"`
	UpdatedAt time.Time `bson:"updated_at"`
}
