package repository

import (
	"context"
	"strconv"
	"time"

	"github.com/Mikel-217/smafo/internal/api/auth/structs"
	"github.com/Mikel-217/smafo/utils/cache"
)

const (
	cacheKey = "AUTH_KEY_"
)

type AuthCacheRepo struct {
	c *cache.CacheManager[structs.AuthToken]
}

func CreateNewAuthCacheRepo(ctx context.Context, defaultExpire time.Time) *AuthCacheRepo {
	cManager := cache.CreateNewCacheManager[structs.AuthToken](defaultExpire)
	cManager.RunBackgroundCleaner(ctx)

	return &AuthCacheRepo{
		c: cManager,
	}
}

func (a *AuthCacheRepo) GetToken(ctx context.Context, userId uint) (structs.AuthToken, error) {
	return a.c.GetItemByKey(cacheKey + strconv.Itoa(int(userId)))
}

func (a *AuthCacheRepo) CreateToken(ctx context.Context, userId uint, token structs.AuthToken) error {
	a.c.CreateOrUpdateItem(cacheKey+strconv.Itoa(int(userId)), token)
	return nil
}

func (a *AuthCacheRepo) DeleteToken(ctx context.Context, userId uint) error {
	a.c.RemoveItem(cacheKey + strconv.Itoa(int(userId)))
	return nil
}
