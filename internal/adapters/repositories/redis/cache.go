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

type cache struct {
	Rdb *redis.Client
}

func RedisInit(Addr string) (*cache, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr: Addr,
	})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		return nil, err
	}

	return &cache{Rdb: rdb}, nil
}

func (R *cache) SaveCharacters() (error, bool) {
	if num, _ := R.Rdb.DBSize(context.Background()).Result(); num != 0 {
		return errors.New("not Empty"), true
	}

	for i := 1; i <= 42; i++ {
		link := fmt.Sprintf("https://rickandmortyapi.com/api/character/?page=%d", i)
		resp, err := http.Get(link)
		if err != nil {
			return err, false
		}
		defer resp.Body.Close()

		var Response domain.Response
		if err := json.NewDecoder(resp.Body).Decode(&Response); err != nil {
			return err, false
		}
		for _, char := range Response.Results {

			charJSON, err := json.Marshal(char)
			if err != nil {
				return err, false
			}
			err = R.Rdb.Set(context.Background(), strconv.Itoa(char.ID), charJSON, 0).Err()
			if err != nil {
				return err, false
			}

		}

	}

	return nil, true
}

func (R *cache) ReadCharacters(id string) (domain.RickyMorty, error) {
	char, err := R.Rdb.Get(context.Background(), id).Result()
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

func (R *cache) DeleteCharacters(id string) error {
	return R.Rdb.Del(context.Background(), id).Err()
}
