package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"board/internal/core/domain"

	"github.com/redis/go-redis/v9"
)

var Ctx = context.Background()

type PostRedis struct {
	Rdb *redis.Client
}

func RedisInit(Addr string) *PostRedis {
	rdb := redis.NewClient(&redis.Options{
		Addr:     Addr,
		Password: "",
		DB:       0,
	})

	return &PostRedis{Rdb: rdb}
}

func (R *PostRedis) SaveCharacters() (error, bool) {
	if num, _ := R.Rdb.DBSize(Ctx).Result(); num != 0 {
		return errors.New("not Empty"), true
	}

	for i := 1; i <= 826; i++ {
		link := fmt.Sprintf("https://rickandmortyapi.com/api/character/%d", i)
		resp, err := http.Get(link)
		if err != nil {
			return err, false
		}
		defer resp.Body.Close()
		var character domain.RickyMorty
		if err := json.NewDecoder(resp.Body).Decode(&character); err != nil {
			return err, false
		}
		charJSON, err := json.Marshal(character)
		if err != nil {
			return err, false
		}
		err = R.Rdb.Set(Ctx, strconv.Itoa(character.ID), charJSON, 0).Err()
		if err != nil {
			return err, false
		}
	}

	return nil, true
}

func (R *PostRedis) ReadCharacters(id string) (domain.RickyMorty, error) {
	char, err := R.Rdb.Get(Ctx, id).Result()
	if err != nil {
		return domain.RickyMorty{}, err
	}
	var Character domain.RickyMorty
	err = json.Unmarshal([]byte(char), &Character)
	if err != nil {
		return domain.RickyMorty{}, err
	}

	return Character, nil
}

func (R *PostRedis) DeleteCharacters(id string) error {
	return R.Rdb.Del(Ctx, id).Err()
}
