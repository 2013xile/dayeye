package server

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"

	"go.laravel.com/db"

	"time"
)

func (a *app) demoLogin(ctx context.Context, role string) (*response[User], error) {
	id := map[string]string{"sales": "linxia", "manager": "chenzhou", "admin": "zhouming"}[role]
	if id == "" {
		return nil, failure(404)
	}
	return a.signIn(ctx, id)
}
func stamp(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000000000Z") }

// Existing demo databases also need the new account. Preserve any team changes.
func (a *app) seedManager(ctx context.Context, tx *db.DB) error {
	_, err := tx.Exec(ctx, `INSERT INTO users(id,display_name,email,password_hash,role,team_id)
 SELECT 'chenzhou','陈舟','chenzhou@yuanfan.example',?,'manager','A'
 WHERE NOT EXISTS(SELECT 1 FROM users WHERE id='chenzhou')`, "!")
	if err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	a.demo = true
	return nil
}
func (a *app) seed(ctx context.Context) error {
	tx, e := a.d.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	_, e = tx.SelectOne[int](ctx, "SELECT singleton FROM demo_marker")
	if e == nil {
		return a.seedManager(ctx, tx)
	}
	if !db.IsNotFound(e) {
		return e
	}
	// Never grant demo access on an initialized non-demo database.
	empty, e := needsSetup(ctx, tx)
	if e != nil {
		return e
	}
	if !empty {
		return errors.New("demo mode requires an empty or demo database")
	}
	if _, e = tx.Exec(ctx, "INSERT INTO demo_marker VALUES(1)"); e != nil {
		return e
	}
	for _, u := range [][4]string{{"linxia", "林夏", "sales", "A"}, {"songyi", "宋毅", "sales", "A"}, {"helin", "何琳", "sales", "B"}, {"zhouming", "周明", "admin", ""}} {
		if _, e = tx.Exec(ctx, "INSERT INTO users(id,display_name,email,password_hash,role,team_id) VALUES(?,?,?,?,?,?)", u[0], u[1], u[0]+"@yuanfan.example", "!", u[2], u[3]); e != nil {
			return e
		}
	}
	now := a.now()
	for i, row := range samples {
		id := fmt.Sprintf("c%02d", i+1)
		var date any
		if row.stage != "won" {
			date = now.AddDate(0, 0, row.days).Format(time.DateOnly)
		}
		at := stamp(now.AddDate(0, 0, row.ago))
		if _, e = tx.Exec(ctx, "INSERT INTO customers VALUES(?,?,?,?,?,?,?,?)", id, row.name, row.owner, row.stage, date, row.version, at, at); e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, "INSERT INTO follow_ups VALUES(?,?,?,?,?,?,?)", rand.Text(), id, row.owner, row.note, row.stage, date, at); e != nil {
			return e
		}
	}
	return a.seedManager(ctx, tx)
}

var samples = []struct {
	name, owner, stage, note string
	days, version, ago       int
}{
	{"Nordlicht GmbH", "linxia", "quoted", "已发送 FOB 宁波 20GP 正式报价单，客户内部比价中。", -2, 3, -6},
	{"Rheinwerk Parts", "linxia", "sampled", "DHL 样品已签收，约好本周跟进实测反馈。", -4, 2, -12},
	{"Helios Lighting BV", "linxia", "negotiating", "客户申请 30 天 OA 账期，待内部确认。", -3, 4, -8},
	{"Kestrel Marine UK", "linxia", "contacted", "展会后电话接通，需补充 CE 认证清单。", -1, 1, -5},
	{"Vega Home Spain", "linxia", "quoted", "发出两款包装报价，今天确认节前下单窗口。", 0, 2, -4},
	{"Polaris Tools AB", "linxia", "sampled", "寄出二代改良样品，今天回访测试结论。", 0, 2, -7},
	{"Solstice Retail SAS", "linxia", "new", "独立站询盘，需求 500 套定制铝壳。", 0, 1, -2},
	{"Danube Auto GmbH", "linxia", "negotiating", "确认 MOQ 1000 件单价，今天核对合同条款。", 0, 3, -3},
	{"Alpen Outdoor AG", "linxia", "quoted", "客户假期后复盘报价。", 3, 1, -2},
	{"Fjord Kitchen AS", "linxia", "contacted", "已发送英文产品目录。", 4, 1, -2},
	{"Tiber Supply Srl", "linxia", "new", "新录入意大利批发商线索。", 5, 1, -1},
	{"Orchard Living Ltd", "linxia", "sampled", "样品在途，预计月底到达。", 6, 2, -1},
	{"Celtic Craft IE", "linxia", "quoted", "新年后确认 Q1 采购预算。", 10, 1, -1},
	{"Atlas Hardware PL", "linxia", "contacted", "预约元旦后视频看厂。", 11, 1, -1},
	{"Lumen Studio NL", "linxia", "new", "老客户转介绍线索。", 12, 1, 0},
	{"Mirasol Import MX", "linxia", "quoted", "已报 CIF 曼萨尼约海运价。", 13, 2, 0},
	{"Boreal Energy FI", "linxia", "won", "已收 30% 定金，转生产排期。", 0, 5, -14},
	{"Mercator Tech DE", "linxia", "won", "首单签约完成。", 0, 4, -9},
	{"Verona Textile Srl", "songyi", "quoted", "色卡报价已发，待客户回邮。", -3, 2, -8},
	{"Harbor Goods AU", "songyi", "contacted", "今天确认澳标插头规格。", 0, 1, -3},
	{"Pacific Craft JP", "helin", "negotiating", "日方质检条款协商中。", -5, 3, -10},
}
