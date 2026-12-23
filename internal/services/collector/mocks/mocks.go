package mocks

import (
	"context"

	"github.com/Niptlox/stalcraft-auction/internal/models"
	mock "github.com/stretchr/testify/mock"
)

func NewSource(t interface {
	mock.TestingT
	Cleanup(func())
}) *Source {
	if helper, ok := t.(interface{ Helper() }); ok {
		helper.Helper()
	}

	mock := &Source{}
	mock.Mock.Test(t)

	t.Cleanup(func() {
		if helper, ok := t.(interface{ Helper() }); ok {
			helper.Helper()
		}
		mock.AssertExpectations(t)
	})

	return mock
}

type Source struct {
	mock.Mock
}

type Source_Expecter struct {
	mock *mock.Mock
}

func (_m *Source) EXPECT() *Source_Expecter {
	return &Source_Expecter{mock: &_m.Mock}
}

func (_mock *Source) Page(context1 context.Context, s string, n int) ([]models.HistoryRecord, error) {
	ret := _mock.Called(context1, s, n)

	if len(ret) == 0 {
		panic("no return value specified for Page")
	}

	var r0 []models.HistoryRecord
	var r1 error
	if returnFunc, ok := ret.Get(0).(func(context.Context, string, int) ([]models.HistoryRecord, error)); ok {
		return returnFunc(context1, s, n)
	}
	if returnFunc, ok := ret.Get(0).(func(context.Context, string, int) []models.HistoryRecord); ok {
		r0 = returnFunc(context1, s, n)
	} else {
		if ret.Get(0) != nil {
			r0 = ret.Get(0).([]models.HistoryRecord)
		}
	}
	if returnFunc, ok := ret.Get(1).(func(context.Context, string, int) error); ok {
		r1 = returnFunc(context1, s, n)
	} else {
		r1 = ret.Error(1)
	}
	return r0, r1
}

type Source_Page_Call struct {
	*mock.Call
}

func (_e *Source_Expecter) Page(context1 any, s any, n any) *Source_Page_Call {
	return &Source_Page_Call{Call: _e.mock.On("Page", context1, s, n)}
}

func (_c *Source_Page_Call) Run(run func(context1 context.Context, s string, n int)) *Source_Page_Call {
	_c.Call.Run(func(args mock.Arguments) {
		var arg0 context.Context
		if args[0] != nil {
			arg0 = args[0].(context.Context)
		}
		var arg1 string
		if args[1] != nil {
			arg1 = args[1].(string)
		}
		var arg2 int
		if args[2] != nil {
			arg2 = args[2].(int)
		}
		run(
			arg0,
			arg1,
			arg2,
		)
	})
	return _c
}

func (_c *Source_Page_Call) Return(historyRecords []models.HistoryRecord, err error) *Source_Page_Call {
	_c.Call.Return(historyRecords, err)
	return _c
}

func (_c *Source_Page_Call) RunAndReturn(run func(context1 context.Context, s string, n int) ([]models.HistoryRecord, error)) *Source_Page_Call {
	_c.Call.Return(run)
	return _c
}

func NewResultSender(t interface {
	mock.TestingT
	Cleanup(func())
}) *ResultSender {
	if helper, ok := t.(interface{ Helper() }); ok {
		helper.Helper()
	}

	mock := &ResultSender{}
	mock.Mock.Test(t)

	t.Cleanup(func() {
		if helper, ok := t.(interface{ Helper() }); ok {
			helper.Helper()
		}
		mock.AssertExpectations(t)
	})

	return mock
}

type ResultSender struct {
	mock.Mock
}

type ResultSender_Expecter struct {
	mock *mock.Mock
}

func (_m *ResultSender) EXPECT() *ResultSender_Expecter {
	return &ResultSender_Expecter{mock: &_m.Mock}
}

func (_mock *ResultSender) Send(context1 context.Context, s string, historyResult models.HistoryResult) error {
	ret := _mock.Called(context1, s, historyResult)

	if len(ret) == 0 {
		panic("no return value specified for Send")
	}

	var r0 error
	if returnFunc, ok := ret.Get(0).(func(context.Context, string, models.HistoryResult) error); ok {
		r0 = returnFunc(context1, s, historyResult)
	} else {
		r0 = ret.Error(0)
	}
	return r0
}

type ResultSender_Send_Call struct {
	*mock.Call
}

func (_e *ResultSender_Expecter) Send(context1 any, s any, historyResult any) *ResultSender_Send_Call {
	return &ResultSender_Send_Call{Call: _e.mock.On("Send", context1, s, historyResult)}
}

func (_c *ResultSender_Send_Call) Run(run func(context1 context.Context, s string, historyResult models.HistoryResult)) *ResultSender_Send_Call {
	_c.Call.Run(func(args mock.Arguments) {
		var arg0 context.Context
		if args[0] != nil {
			arg0 = args[0].(context.Context)
		}
		var arg1 string
		if args[1] != nil {
			arg1 = args[1].(string)
		}
		var arg2 models.HistoryResult
		if args[2] != nil {
			arg2 = args[2].(models.HistoryResult)
		}
		run(
			arg0,
			arg1,
			arg2,
		)
	})
	return _c
}

func (_c *ResultSender_Send_Call) Return(err error) *ResultSender_Send_Call {
	_c.Call.Return(err)
	return _c
}

func (_c *ResultSender_Send_Call) RunAndReturn(run func(context1 context.Context, s string, historyResult models.HistoryResult) error) *ResultSender_Send_Call {
	_c.Call.Return(run)
	return _c
}
