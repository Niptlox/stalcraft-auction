package mocks

import (
	"context"

	"github.com/Niptlox/stalcraft-auction/internal/models"
	mock "github.com/stretchr/testify/mock"
)

func NewStorage(t interface {
	mock.TestingT
	Cleanup(func())
}) *Storage {
	if helper, ok := t.(interface{ Helper() }); ok {
		helper.Helper()
	}

	mock := &Storage{}
	mock.Mock.Test(t)

	t.Cleanup(func() {
		if helper, ok := t.(interface{ Helper() }); ok {
			helper.Helper()
		}
		mock.AssertExpectations(t)
	})

	return mock
}

type Storage struct {
	mock.Mock
}

type Storage_Expecter struct {
	mock *mock.Mock
}

func (_m *Storage) EXPECT() *Storage_Expecter {
	return &Storage_Expecter{mock: &_m.Mock}
}

func (_mock *Storage) CreateTasks(context1 context.Context, s string, historyRequests []models.HistoryRequest) error {
	ret := _mock.Called(context1, s, historyRequests)

	if len(ret) == 0 {
		panic("no return value specified for CreateTasks")
	}

	var r0 error
	if returnFunc, ok := ret.Get(0).(func(context.Context, string, []models.HistoryRequest) error); ok {
		r0 = returnFunc(context1, s, historyRequests)
	} else {
		r0 = ret.Error(0)
	}
	return r0
}

type Storage_CreateTasks_Call struct {
	*mock.Call
}

func (_e *Storage_Expecter) CreateTasks(context1 any, s any, historyRequests any) *Storage_CreateTasks_Call {
	return &Storage_CreateTasks_Call{Call: _e.mock.On("CreateTasks", context1, s, historyRequests)}
}

func (_c *Storage_CreateTasks_Call) Run(run func(context1 context.Context, s string, historyRequests []models.HistoryRequest)) *Storage_CreateTasks_Call {
	_c.Call.Run(func(args mock.Arguments) {
		var arg0 context.Context
		if args[0] != nil {
			arg0 = args[0].(context.Context)
		}
		var arg1 string
		if args[1] != nil {
			arg1 = args[1].(string)
		}
		var arg2 []models.HistoryRequest
		if args[2] != nil {
			arg2 = args[2].([]models.HistoryRequest)
		}
		run(
			arg0,
			arg1,
			arg2,
		)
	})
	return _c
}

func (_c *Storage_CreateTasks_Call) Return(err error) *Storage_CreateTasks_Call {
	_c.Call.Return(err)
	return _c
}

func (_c *Storage_CreateTasks_Call) RunAndReturn(run func(context1 context.Context, s string, historyRequests []models.HistoryRequest) error) *Storage_CreateTasks_Call {
	_c.Call.Return(run)
	return _c
}

func (_mock *Storage) FailTasks(context1 context.Context, s string) error {
	ret := _mock.Called(context1, s)

	if len(ret) == 0 {
		panic("no return value specified for FailTasks")
	}

	var r0 error
	if returnFunc, ok := ret.Get(0).(func(context.Context, string) error); ok {
		r0 = returnFunc(context1, s)
	} else {
		r0 = ret.Error(0)
	}
	return r0
}

type Storage_FailTasks_Call struct {
	*mock.Call
}

func (_e *Storage_Expecter) FailTasks(context1 any, s any) *Storage_FailTasks_Call {
	return &Storage_FailTasks_Call{Call: _e.mock.On("FailTasks", context1, s)}
}

func (_c *Storage_FailTasks_Call) Run(run func(context1 context.Context, s string)) *Storage_FailTasks_Call {
	_c.Call.Run(func(args mock.Arguments) {
		var arg0 context.Context
		if args[0] != nil {
			arg0 = args[0].(context.Context)
		}
		var arg1 string
		if args[1] != nil {
			arg1 = args[1].(string)
		}
		run(
			arg0,
			arg1,
		)
	})
	return _c
}

func (_c *Storage_FailTasks_Call) Return(err error) *Storage_FailTasks_Call {
	_c.Call.Return(err)
	return _c
}

func (_c *Storage_FailTasks_Call) RunAndReturn(run func(context1 context.Context, s string) error) *Storage_FailTasks_Call {
	_c.Call.Return(run)
	return _c
}

func (_mock *Storage) GetHistory(context1 context.Context, historyFilter models.HistoryFilter) ([]models.HistoryRecord, error) {
	ret := _mock.Called(context1, historyFilter)

	if len(ret) == 0 {
		panic("no return value specified for GetHistory")
	}

	var r0 []models.HistoryRecord
	var r1 error
	if returnFunc, ok := ret.Get(0).(func(context.Context, models.HistoryFilter) ([]models.HistoryRecord, error)); ok {
		return returnFunc(context1, historyFilter)
	}
	if returnFunc, ok := ret.Get(0).(func(context.Context, models.HistoryFilter) []models.HistoryRecord); ok {
		r0 = returnFunc(context1, historyFilter)
	} else {
		if ret.Get(0) != nil {
			r0 = ret.Get(0).([]models.HistoryRecord)
		}
	}
	if returnFunc, ok := ret.Get(1).(func(context.Context, models.HistoryFilter) error); ok {
		r1 = returnFunc(context1, historyFilter)
	} else {
		r1 = ret.Error(1)
	}
	return r0, r1
}

type Storage_GetHistory_Call struct {
	*mock.Call
}

func (_e *Storage_Expecter) GetHistory(context1 any, historyFilter any) *Storage_GetHistory_Call {
	return &Storage_GetHistory_Call{Call: _e.mock.On("GetHistory", context1, historyFilter)}
}

func (_c *Storage_GetHistory_Call) Run(run func(context1 context.Context, historyFilter models.HistoryFilter)) *Storage_GetHistory_Call {
	_c.Call.Run(func(args mock.Arguments) {
		var arg0 context.Context
		if args[0] != nil {
			arg0 = args[0].(context.Context)
		}
		var arg1 models.HistoryFilter
		if args[1] != nil {
			arg1 = args[1].(models.HistoryFilter)
		}
		run(
			arg0,
			arg1,
		)
	})
	return _c
}

func (_c *Storage_GetHistory_Call) Return(historyRecords []models.HistoryRecord, err error) *Storage_GetHistory_Call {
	_c.Call.Return(historyRecords, err)
	return _c
}

func (_c *Storage_GetHistory_Call) RunAndReturn(run func(context1 context.Context, historyFilter models.HistoryFilter) ([]models.HistoryRecord, error)) *Storage_GetHistory_Call {
	_c.Call.Return(run)
	return _c
}

func (_mock *Storage) GetItem(context1 context.Context, n int64) (models.Item, error) {
	ret := _mock.Called(context1, n)

	if len(ret) == 0 {
		panic("no return value specified for GetItem")
	}

	var r0 models.Item
	var r1 error
	if returnFunc, ok := ret.Get(0).(func(context.Context, int64) (models.Item, error)); ok {
		return returnFunc(context1, n)
	}
	if returnFunc, ok := ret.Get(0).(func(context.Context, int64) models.Item); ok {
		r0 = returnFunc(context1, n)
	} else {
		r0 = ret.Get(0).(models.Item)
	}
	if returnFunc, ok := ret.Get(1).(func(context.Context, int64) error); ok {
		r1 = returnFunc(context1, n)
	} else {
		r1 = ret.Error(1)
	}
	return r0, r1
}

type Storage_GetItem_Call struct {
	*mock.Call
}

func (_e *Storage_Expecter) GetItem(context1 any, n any) *Storage_GetItem_Call {
	return &Storage_GetItem_Call{Call: _e.mock.On("GetItem", context1, n)}
}

func (_c *Storage_GetItem_Call) Run(run func(context1 context.Context, n int64)) *Storage_GetItem_Call {
	_c.Call.Run(func(args mock.Arguments) {
		var arg0 context.Context
		if args[0] != nil {
			arg0 = args[0].(context.Context)
		}
		var arg1 int64
		if args[1] != nil {
			arg1 = args[1].(int64)
		}
		run(
			arg0,
			arg1,
		)
	})
	return _c
}

func (_c *Storage_GetItem_Call) Return(item models.Item, err error) *Storage_GetItem_Call {
	_c.Call.Return(item, err)
	return _c
}

func (_c *Storage_GetItem_Call) RunAndReturn(run func(context1 context.Context, n int64) (models.Item, error)) *Storage_GetItem_Call {
	_c.Call.Return(run)
	return _c
}

func (_mock *Storage) GetItemBySeed(context1 context.Context, s string) (models.Item, error) {
	ret := _mock.Called(context1, s)

	if len(ret) == 0 {
		panic("no return value specified for GetItemBySeed")
	}

	var r0 models.Item
	var r1 error
	if returnFunc, ok := ret.Get(0).(func(context.Context, string) (models.Item, error)); ok {
		return returnFunc(context1, s)
	}
	if returnFunc, ok := ret.Get(0).(func(context.Context, string) models.Item); ok {
		r0 = returnFunc(context1, s)
	} else {
		r0 = ret.Get(0).(models.Item)
	}
	if returnFunc, ok := ret.Get(1).(func(context.Context, string) error); ok {
		r1 = returnFunc(context1, s)
	} else {
		r1 = ret.Error(1)
	}
	return r0, r1
}

type Storage_GetItemBySeed_Call struct {
	*mock.Call
}

func (_e *Storage_Expecter) GetItemBySeed(context1 any, s any) *Storage_GetItemBySeed_Call {
	return &Storage_GetItemBySeed_Call{Call: _e.mock.On("GetItemBySeed", context1, s)}
}

func (_c *Storage_GetItemBySeed_Call) Run(run func(context1 context.Context, s string)) *Storage_GetItemBySeed_Call {
	_c.Call.Run(func(args mock.Arguments) {
		var arg0 context.Context
		if args[0] != nil {
			arg0 = args[0].(context.Context)
		}
		var arg1 string
		if args[1] != nil {
			arg1 = args[1].(string)
		}
		run(
			arg0,
			arg1,
		)
	})
	return _c
}

func (_c *Storage_GetItemBySeed_Call) Return(item models.Item, err error) *Storage_GetItemBySeed_Call {
	_c.Call.Return(item, err)
	return _c
}

func (_c *Storage_GetItemBySeed_Call) RunAndReturn(run func(context1 context.Context, s string) (models.Item, error)) *Storage_GetItemBySeed_Call {
	_c.Call.Return(run)
	return _c
}

func (_mock *Storage) GetItems(context1 context.Context) ([]models.Item, error) {
	ret := _mock.Called(context1)

	if len(ret) == 0 {
		panic("no return value specified for GetItems")
	}

	var r0 []models.Item
	var r1 error
	if returnFunc, ok := ret.Get(0).(func(context.Context) ([]models.Item, error)); ok {
		return returnFunc(context1)
	}
	if returnFunc, ok := ret.Get(0).(func(context.Context) []models.Item); ok {
		r0 = returnFunc(context1)
	} else {
		if ret.Get(0) != nil {
			r0 = ret.Get(0).([]models.Item)
		}
	}
	if returnFunc, ok := ret.Get(1).(func(context.Context) error); ok {
		r1 = returnFunc(context1)
	} else {
		r1 = ret.Error(1)
	}
	return r0, r1
}

type Storage_GetItems_Call struct {
	*mock.Call
}

func (_e *Storage_Expecter) GetItems(context1 any) *Storage_GetItems_Call {
	return &Storage_GetItems_Call{Call: _e.mock.On("GetItems", context1)}
}

func (_c *Storage_GetItems_Call) Run(run func(context1 context.Context)) *Storage_GetItems_Call {
	_c.Call.Run(func(args mock.Arguments) {
		var arg0 context.Context
		if args[0] != nil {
			arg0 = args[0].(context.Context)
		}
		run(
			arg0,
		)
	})
	return _c
}

func (_c *Storage_GetItems_Call) Return(items []models.Item, err error) *Storage_GetItems_Call {
	_c.Call.Return(items, err)
	return _c
}

func (_c *Storage_GetItems_Call) RunAndReturn(run func(context1 context.Context) ([]models.Item, error)) *Storage_GetItems_Call {
	_c.Call.Return(run)
	return _c
}

func (_mock *Storage) GetStatus(context1 context.Context, s string) ([]models.CollectionItem, error) {
	ret := _mock.Called(context1, s)

	if len(ret) == 0 {
		panic("no return value specified for GetStatus")
	}

	var r0 []models.CollectionItem
	var r1 error
	if returnFunc, ok := ret.Get(0).(func(context.Context, string) ([]models.CollectionItem, error)); ok {
		return returnFunc(context1, s)
	}
	if returnFunc, ok := ret.Get(0).(func(context.Context, string) []models.CollectionItem); ok {
		r0 = returnFunc(context1, s)
	} else {
		if ret.Get(0) != nil {
			r0 = ret.Get(0).([]models.CollectionItem)
		}
	}
	if returnFunc, ok := ret.Get(1).(func(context.Context, string) error); ok {
		r1 = returnFunc(context1, s)
	} else {
		r1 = ret.Error(1)
	}
	return r0, r1
}

type Storage_GetStatus_Call struct {
	*mock.Call
}

func (_e *Storage_Expecter) GetStatus(context1 any, s any) *Storage_GetStatus_Call {
	return &Storage_GetStatus_Call{Call: _e.mock.On("GetStatus", context1, s)}
}

func (_c *Storage_GetStatus_Call) Run(run func(context1 context.Context, s string)) *Storage_GetStatus_Call {
	_c.Call.Run(func(args mock.Arguments) {
		var arg0 context.Context
		if args[0] != nil {
			arg0 = args[0].(context.Context)
		}
		var arg1 string
		if args[1] != nil {
			arg1 = args[1].(string)
		}
		run(
			arg0,
			arg1,
		)
	})
	return _c
}

func (_c *Storage_GetStatus_Call) Return(collectionItems []models.CollectionItem, err error) *Storage_GetStatus_Call {
	_c.Call.Return(collectionItems, err)
	return _c
}

func (_c *Storage_GetStatus_Call) RunAndReturn(run func(context1 context.Context, s string) ([]models.CollectionItem, error)) *Storage_GetStatus_Call {
	_c.Call.Return(run)
	return _c
}

func NewCatalogCache(t interface {
	mock.TestingT
	Cleanup(func())
}) *CatalogCache {
	if helper, ok := t.(interface{ Helper() }); ok {
		helper.Helper()
	}

	mock := &CatalogCache{}
	mock.Mock.Test(t)

	t.Cleanup(func() {
		if helper, ok := t.(interface{ Helper() }); ok {
			helper.Helper()
		}
		mock.AssertExpectations(t)
	})

	return mock
}

type CatalogCache struct {
	mock.Mock
}

type CatalogCache_Expecter struct {
	mock *mock.Mock
}

func (_m *CatalogCache) EXPECT() *CatalogCache_Expecter {
	return &CatalogCache_Expecter{mock: &_m.Mock}
}

func (_mock *CatalogCache) Get(context1 context.Context) ([]models.Item, bool) {
	ret := _mock.Called(context1)

	if len(ret) == 0 {
		panic("no return value specified for Get")
	}

	var r0 []models.Item
	var r1 bool
	if returnFunc, ok := ret.Get(0).(func(context.Context) ([]models.Item, bool)); ok {
		return returnFunc(context1)
	}
	if returnFunc, ok := ret.Get(0).(func(context.Context) []models.Item); ok {
		r0 = returnFunc(context1)
	} else {
		if ret.Get(0) != nil {
			r0 = ret.Get(0).([]models.Item)
		}
	}
	if returnFunc, ok := ret.Get(1).(func(context.Context) bool); ok {
		r1 = returnFunc(context1)
	} else {
		r1 = ret.Get(1).(bool)
	}
	return r0, r1
}

type CatalogCache_Get_Call struct {
	*mock.Call
}

func (_e *CatalogCache_Expecter) Get(context1 any) *CatalogCache_Get_Call {
	return &CatalogCache_Get_Call{Call: _e.mock.On("Get", context1)}
}

func (_c *CatalogCache_Get_Call) Run(run func(context1 context.Context)) *CatalogCache_Get_Call {
	_c.Call.Run(func(args mock.Arguments) {
		var arg0 context.Context
		if args[0] != nil {
			arg0 = args[0].(context.Context)
		}
		run(
			arg0,
		)
	})
	return _c
}

func (_c *CatalogCache_Get_Call) Return(items []models.Item, b bool) *CatalogCache_Get_Call {
	_c.Call.Return(items, b)
	return _c
}

func (_c *CatalogCache_Get_Call) RunAndReturn(run func(context1 context.Context) ([]models.Item, bool)) *CatalogCache_Get_Call {
	_c.Call.Return(run)
	return _c
}

func (_mock *CatalogCache) Set(context1 context.Context, items []models.Item) {
	_mock.Called(context1, items)
	return
}

type CatalogCache_Set_Call struct {
	*mock.Call
}

func (_e *CatalogCache_Expecter) Set(context1 any, items any) *CatalogCache_Set_Call {
	return &CatalogCache_Set_Call{Call: _e.mock.On("Set", context1, items)}
}

func (_c *CatalogCache_Set_Call) Run(run func(context1 context.Context, items []models.Item)) *CatalogCache_Set_Call {
	_c.Call.Run(func(args mock.Arguments) {
		var arg0 context.Context
		if args[0] != nil {
			arg0 = args[0].(context.Context)
		}
		var arg1 []models.Item
		if args[1] != nil {
			arg1 = args[1].([]models.Item)
		}
		run(
			arg0,
			arg1,
		)
	})
	return _c
}

func (_c *CatalogCache_Set_Call) Return() *CatalogCache_Set_Call {
	_c.Call.Return()
	return _c
}

func (_c *CatalogCache_Set_Call) RunAndReturn(run func(context1 context.Context, items []models.Item)) *CatalogCache_Set_Call {
	_c.Run(run)
	return _c
}

func NewPublisher(t interface {
	mock.TestingT
	Cleanup(func())
}) *Publisher {
	if helper, ok := t.(interface{ Helper() }); ok {
		helper.Helper()
	}

	mock := &Publisher{}
	mock.Mock.Test(t)

	t.Cleanup(func() {
		if helper, ok := t.(interface{ Helper() }); ok {
			helper.Helper()
		}
		mock.AssertExpectations(t)
	})

	return mock
}

type Publisher struct {
	mock.Mock
}

type Publisher_Expecter struct {
	mock *mock.Mock
}

func (_m *Publisher) EXPECT() *Publisher_Expecter {
	return &Publisher_Expecter{mock: &_m.Mock}
}

func (_mock *Publisher) Publish(context1 context.Context, s string, historyRequests []models.HistoryRequest) error {
	ret := _mock.Called(context1, s, historyRequests)

	if len(ret) == 0 {
		panic("no return value specified for Publish")
	}

	var r0 error
	if returnFunc, ok := ret.Get(0).(func(context.Context, string, []models.HistoryRequest) error); ok {
		r0 = returnFunc(context1, s, historyRequests)
	} else {
		r0 = ret.Error(0)
	}
	return r0
}

type Publisher_Publish_Call struct {
	*mock.Call
}

func (_e *Publisher_Expecter) Publish(context1 any, s any, historyRequests any) *Publisher_Publish_Call {
	return &Publisher_Publish_Call{Call: _e.mock.On("Publish", context1, s, historyRequests)}
}

func (_c *Publisher_Publish_Call) Run(run func(context1 context.Context, s string, historyRequests []models.HistoryRequest)) *Publisher_Publish_Call {
	_c.Call.Run(func(args mock.Arguments) {
		var arg0 context.Context
		if args[0] != nil {
			arg0 = args[0].(context.Context)
		}
		var arg1 string
		if args[1] != nil {
			arg1 = args[1].(string)
		}
		var arg2 []models.HistoryRequest
		if args[2] != nil {
			arg2 = args[2].([]models.HistoryRequest)
		}
		run(
			arg0,
			arg1,
			arg2,
		)
	})
	return _c
}

func (_c *Publisher_Publish_Call) Return(err error) *Publisher_Publish_Call {
	_c.Call.Return(err)
	return _c
}

func (_c *Publisher_Publish_Call) RunAndReturn(run func(context1 context.Context, s string, historyRequests []models.HistoryRequest) error) *Publisher_Publish_Call {
	_c.Call.Return(run)
	return _c
}

func NewResultStorage(t interface {
	mock.TestingT
	Cleanup(func())
}) *ResultStorage {
	if helper, ok := t.(interface{ Helper() }); ok {
		helper.Helper()
	}

	mock := &ResultStorage{}
	mock.Mock.Test(t)

	t.Cleanup(func() {
		if helper, ok := t.(interface{ Helper() }); ok {
			helper.Helper()
		}
		mock.AssertExpectations(t)
	})

	return mock
}

type ResultStorage struct {
	mock.Mock
}

type ResultStorage_Expecter struct {
	mock *mock.Mock
}

func (_m *ResultStorage) EXPECT() *ResultStorage_Expecter {
	return &ResultStorage_Expecter{mock: &_m.Mock}
}

func (_mock *ResultStorage) FailItem(context1 context.Context, s string, s1 string) error {
	ret := _mock.Called(context1, s, s1)

	if len(ret) == 0 {
		panic("no return value specified for FailItem")
	}

	var r0 error
	if returnFunc, ok := ret.Get(0).(func(context.Context, string, string) error); ok {
		r0 = returnFunc(context1, s, s1)
	} else {
		r0 = ret.Error(0)
	}
	return r0
}

type ResultStorage_FailItem_Call struct {
	*mock.Call
}

func (_e *ResultStorage_Expecter) FailItem(context1 any, s any, s1 any) *ResultStorage_FailItem_Call {
	return &ResultStorage_FailItem_Call{Call: _e.mock.On("FailItem", context1, s, s1)}
}

func (_c *ResultStorage_FailItem_Call) Run(run func(context1 context.Context, s string, s1 string)) *ResultStorage_FailItem_Call {
	_c.Call.Run(func(args mock.Arguments) {
		var arg0 context.Context
		if args[0] != nil {
			arg0 = args[0].(context.Context)
		}
		var arg1 string
		if args[1] != nil {
			arg1 = args[1].(string)
		}
		var arg2 string
		if args[2] != nil {
			arg2 = args[2].(string)
		}
		run(
			arg0,
			arg1,
			arg2,
		)
	})
	return _c
}

func (_c *ResultStorage_FailItem_Call) Return(err error) *ResultStorage_FailItem_Call {
	_c.Call.Return(err)
	return _c
}

func (_c *ResultStorage_FailItem_Call) RunAndReturn(run func(context1 context.Context, s string, s1 string) error) *ResultStorage_FailItem_Call {
	_c.Call.Return(run)
	return _c
}

func (_mock *ResultStorage) SaveResult(context1 context.Context, s string, s1 string, historyRecords []models.HistoryRecord) error {
	ret := _mock.Called(context1, s, s1, historyRecords)

	if len(ret) == 0 {
		panic("no return value specified for SaveResult")
	}

	var r0 error
	if returnFunc, ok := ret.Get(0).(func(context.Context, string, string, []models.HistoryRecord) error); ok {
		r0 = returnFunc(context1, s, s1, historyRecords)
	} else {
		r0 = ret.Error(0)
	}
	return r0
}

type ResultStorage_SaveResult_Call struct {
	*mock.Call
}

func (_e *ResultStorage_Expecter) SaveResult(context1 any, s any, s1 any, historyRecords any) *ResultStorage_SaveResult_Call {
	return &ResultStorage_SaveResult_Call{Call: _e.mock.On("SaveResult", context1, s, s1, historyRecords)}
}

func (_c *ResultStorage_SaveResult_Call) Run(run func(context1 context.Context, s string, s1 string, historyRecords []models.HistoryRecord)) *ResultStorage_SaveResult_Call {
	_c.Call.Run(func(args mock.Arguments) {
		var arg0 context.Context
		if args[0] != nil {
			arg0 = args[0].(context.Context)
		}
		var arg1 string
		if args[1] != nil {
			arg1 = args[1].(string)
		}
		var arg2 string
		if args[2] != nil {
			arg2 = args[2].(string)
		}
		var arg3 []models.HistoryRecord
		if args[3] != nil {
			arg3 = args[3].([]models.HistoryRecord)
		}
		run(
			arg0,
			arg1,
			arg2,
			arg3,
		)
	})
	return _c
}

func (_c *ResultStorage_SaveResult_Call) Return(err error) *ResultStorage_SaveResult_Call {
	_c.Call.Return(err)
	return _c
}

func (_c *ResultStorage_SaveResult_Call) RunAndReturn(run func(context1 context.Context, s string, s1 string, historyRecords []models.HistoryRecord) error) *ResultStorage_SaveResult_Call {
	_c.Call.Return(run)
	return _c
}
