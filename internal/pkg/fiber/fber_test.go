package fiber

import (
	"fiberExample/config"
	"fiberExample/internal/serviceContainer"
	"net/http/httptest"
	"testing"
)

func TestFiber(t *testing.T) {
	t.Run("new fiber", func(t *testing.T) {
		sc := serviceContainer.New(config.NewConfig("./../../../", "APP"))
		f := New(NewCfgDefault(), sc)
		rq := httptest.NewRequest("GET", "/ping", nil)
		rs, err := f.Test(rq)
		if err != nil {
			t.Error(err)
		}
		if rs.StatusCode != 200 {
			t.Error("status code is not 200")
		}
	})
}
