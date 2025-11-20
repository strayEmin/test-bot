package service

//import (
//	"context"
//	"errors"
//	"testing"
//
//	"test-telegram-bot/internal/apperrors"
//	"test-telegram-bot/internal/domain"
//	"test-telegram-bot/pkg/logger"
//)
//
//type stubLogger struct{}
//
//func (m *stubLogger) InitLogger()                                  {}
//func (m *stubLogger) Debug(args ...interface{})                    {}
//func (m *stubLogger) Debugf(template string, args ...interface{})  {}
//func (m *stubLogger) Info(args ...interface{})                     {}
//func (m *stubLogger) Infof(template string, args ...interface{})   {}
//func (m *stubLogger) Warn(args ...interface{})                     {}
//func (m *stubLogger) Warnf(template string, args ...interface{})   {}
//func (m *stubLogger) Error(args ...interface{})                    {}
//func (m *stubLogger) Errorf(template string, args ...interface{})  {}
//func (m *stubLogger) DPanic(args ...interface{})                   {}
//func (m *stubLogger) DPanicf(template string, args ...interface{}) {}
//func (m *stubLogger) Fatal(args ...interface{})                    {}
//func (m *stubLogger) Fatalf(template string, args ...interface{})  {}
//
//type fakeSessionStore struct {
//	getFn    func(ctx context.Context, userID int64) (domain.RegSessionModel, error)
//	createFn func(ctx context.Context, userID int64, session domain.RegSessionModel) error
//	updateFn func(ctx context.Context, userID int64, session domain.RegSessionModel) error
//	deleteFn func(ctx context.Context, userID int64) error
//}
//
//func (f *fakeSessionStore) Get(ctx context.Context, userID int64) (domain.RegSessionModel, error) {
//	if f.getFn != nil {
//		return f.getFn(ctx, userID)
//	}
//	return domain.RegSessionModel{}, nil
//}
//
//func (f *fakeSessionStore) Create(ctx context.Context, userID int64, session domain.RegSessionModel) error {
//	if f.createFn != nil {
//		return f.createFn(ctx, userID, session)
//	}
//	return nil
//}
//
//func (f *fakeSessionStore) Update(ctx context.Context, userID int64, session domain.RegSessionModel) error {
//	if f.updateFn != nil {
//		return f.updateFn(ctx, userID, session)
//	}
//	return nil
//}
//
//func (f *fakeSessionStore) Delete(ctx context.Context, userID int64) error {
//	if f.deleteFn != nil {
//		return f.deleteFn(ctx, userID)
//	}
//	return nil
//}
//
//type fakeTgUserRepo struct {
//	createFn func(ctx context.Context, user domain.TgUserModel) error
//	byIDFn   func(ctx context.Context, userID int64) (domain.TgUserModel, error)
//	updateFn func(ctx context.Context, user domain.TgUserModel) error
//}
//
//func (f *fakeTgUserRepo) Create(ctx context.Context, user domain.TgUserModel) error {
//	if f.createFn != nil {
//		return f.createFn(ctx, user)
//	}
//	return nil
//}
//
//func (f *fakeTgUserRepo) ByID(ctx context.Context, userID int64) (domain.TgUserModel, error) {
//	if f.byIDFn != nil {
//		return f.byIDFn(ctx, userID)
//	}
//	return domain.TgUserModel{}, nil
//}
//
//func (f *fakeTgUserRepo) Update(ctx context.Context, user domain.TgUserModel) error {
//	if f.updateFn != nil {
//		return f.updateFn(ctx, user)
//	}
//	return nil
//}
//
//type fakeRegisteredUserRepo struct {
//	createFn func(ctx context.Context, userModel domain.RegisteredUserModel) error
//	byIDFn   func(ctx context.Context, userID int64) (domain.RegisteredUserModel, error)
//	updateFn func(ctx context.Context, user domain.RegisteredUserModel) error
//}
//
//func (f *fakeRegisteredUserRepo) Create(ctx context.Context, userModel domain.RegisteredUserModel) error {
//	if f.createFn != nil {
//		return f.createFn(ctx, userModel)
//	}
//	return nil
//}
//
//func (f *fakeRegisteredUserRepo) ByID(ctx context.Context, userID int64) (domain.RegisteredUserModel, error) {
//	if f.byIDFn != nil {
//		return f.byIDFn(ctx, userID)
//	}
//	return domain.RegisteredUserModel{}, nil
//}
//
//func (f *fakeRegisteredUserRepo) Update(ctx context.Context, user domain.RegisteredUserModel) error {
//	if f.updateFn != nil {
//		return f.updateFn(ctx, user)
//	}
//	return nil
//}
//
//func newTestService(
//	ss SessionStore,
//	tg TgUserRepo,
//	reg RegisteredUserRepo,
//) RegistrationService {
//	var l logger.Logger = &stubLogger{}
//	return RegistrationService{
//		logger:             l,
//		sessionStore:       ss,
//		tgUserRepo:         tg,
//		registeredUserRepo: reg,
//	}
//}
//
//func TestHandleCommandStart_EmptyUsername(t *testing.T) {
//	svc := newTestService(&fakeSessionStore{}, &fakeTgUserRepo{}, &fakeRegisteredUserRepo{})
//	ctx := context.Background()
//
//	reply, err := svc.HandleCommandStart(ctx, "", 1)
//	if err != nil {
//		t.Fatalf("unexpected error: %v", err)
//	}
//	if reply == "" {
//		t.Fatalf("expected non-empty reply")
//	}
//	if reply[len(reply)-1] == '\n' {
//		t.Fatalf("unexpected trailing newline in reply")
//	}
//}
//
//func TestHandleCommandStart_NewUser(t *testing.T) {
//	var createdUser domain.TgUserModel
//	var createdSession domain.RegSessionModel
//
//	ss := &fakeSessionStore{
//		createFn: func(ctx context.Context, userID int64, session domain.RegSessionModel) error {
//			createdSession = session
//			if session.State != domain.StateRegFullName {
//				t.Fatalf("expected StateRegFullName, got %v", session.State)
//			}
//			if session.Username != "user" {
//				t.Fatalf("unexpected username: %s", session.Username)
//			}
//			return nil
//		},
//	}
//	tg := &fakeTgUserRepo{
//		byIDFn: func(ctx context.Context, userID int64) (domain.TgUserModel, error) {
//			return domain.TgUserModel{}, apperrors.ErrUserNotFound
//		},
//		createFn: func(ctx context.Context, user domain.TgUserModel) error {
//			createdUser = user
//			return nil
//		},
//	}
//	svc := newTestService(ss, tg, &fakeRegisteredUserRepo{})
//	ctx := context.Background()
//
//	reply, err := svc.HandleCommandStart(ctx, "user", 10)
//	if err != nil {
//		t.Fatalf("unexpected error: %v", err)
//	}
//	if createdUser.ID != 10 || createdUser.IsRegistered {
//		t.Fatalf("unexpected tg user created: %+v", createdUser)
//	}
//	if createdSession.Username != "user" || createdSession.State != domain.StateRegFullName {
//		t.Fatalf("unexpected session created: %+v", createdSession)
//	}
//	if reply == "" {
//		t.Fatalf("expected non-empty reply")
//	}
//}
//
//func TestHandleCommandStart_TgUserRepoError(t *testing.T) {
//	tg := &fakeTgUserRepo{
//		byIDFn: func(ctx context.Context, userID int64) (domain.TgUserModel, error) {
//			return domain.TgUserModel{}, errors.New("db down")
//		},
//	}
//	svc := newTestService(&fakeSessionStore{}, tg, &fakeRegisteredUserRepo{})
//	ctx := context.Background()
//
//	reply, err := svc.HandleCommandStart(ctx, "user", 1)
//	if err == nil {
//		t.Fatalf("expected error, got nil")
//	}
//	if reply != "" {
//		t.Fatalf("expected empty reply on error")
//	}
//}
//
//func TestHandleCommandStart_Unregistered_NoSession(t *testing.T) {
//	var createdSession domain.RegSessionModel
//
//	ss := &fakeSessionStore{
//		getFn: func(ctx context.Context, userID int64) (domain.RegSessionModel, error) {
//			return domain.RegSessionModel{}, apperrors.ErrSessionDoesNotExist
//		},
//		createFn: func(ctx context.Context, userID int64, session domain.RegSessionModel) error {
//			createdSession = session
//			return nil
//		},
//	}
//	tg := &fakeTgUserRepo{
//		byIDFn: func(ctx context.Context, userID int64) (domain.TgUserModel, error) {
//			return domain.TgUserModel{ID: userID, IsRegistered: false}, nil
//		},
//	}
//	svc := newTestService(ss, tg, &fakeRegisteredUserRepo{})
//	ctx := context.Background()
//
//	reply, err := svc.HandleCommandStart(ctx, "user", 1)
//	if err != nil {
//		t.Fatalf("unexpected error: %v", err)
//	}
//	if createdSession.Username != "user" || createdSession.State != domain.StateRegFullName {
//		t.Fatalf("unexpected session: %+v", createdSession)
//	}
//	if reply == "" {
//		t.Fatalf("expected non-empty reply")
//	}
//}
//
//func TestHandleCommandStart_Unregistered_WithSession(t *testing.T) {
//	var updatedSession domain.RegSessionModel
//
//	ss := &fakeSessionStore{
//		getFn: func(ctx context.Context, userID int64) (domain.RegSessionModel, error) {
//			return domain.RegSessionModel{State: domain.StateRegPhone, Username: "old"}, nil
//		},
//		updateFn: func(ctx context.Context, userID int64, session domain.RegSessionModel) error {
//			updatedSession = session
//			return nil
//		},
//	}
//	tg := &fakeTgUserRepo{
//		byIDFn: func(ctx context.Context, userID int64) (domain.TgUserModel, error) {
//			return domain.TgUserModel{ID: userID, IsRegistered: false}, nil
//		},
//	}
//	svc := newTestService(ss, tg, &fakeRegisteredUserRepo{})
//	ctx := context.Background()
//
//	reply, err := svc.HandleCommandStart(ctx, "newuser", 1)
//	if err != nil {
//		t.Fatalf("unexpected error: %v", err)
//	}
//	if updatedSession.State != domain.StateRegFullName || updatedSession.Username != "newuser" {
//		t.Fatalf("unexpected updated session: %+v", updatedSession)
//	}
//	if reply != "Введенные данные удалены, повторная попытка регистрации:\nВведите ваш ФИО полностью" {
//		t.Fatalf("unexpected reply: %q", reply)
//	}
//}
//
//func TestHandleCommandStart_AlreadyRegistered(t *testing.T) {
//	tg := &fakeTgUserRepo{
//		byIDFn: func(ctx context.Context, userID int64) (domain.TgUserModel, error) {
//			return domain.TgUserModel{ID: userID, IsRegistered: true}, nil
//		},
//	}
//	regRepo := &fakeRegisteredUserRepo{
//		byIDFn: func(ctx context.Context, userID int64) (domain.RegisteredUserModel, error) {
//			return domain.RegisteredUserModel{
//				ID:       userID,
//				Username: "user",
//				FullName: "Full Name",
//				Phone:    "+1234567890",
//				Email:    "test@example.com",
//			}, nil
//		},
//	}
//	svc := newTestService(&fakeSessionStore{}, tg, regRepo)
//	ctx := context.Background()
//
//	reply, err := svc.HandleCommandStart(ctx, "user", 1)
//	if err != nil {
//		t.Fatalf("unexpected error: %v", err)
//	}
//	if reply == "" {
//		t.Fatalf("expected non-empty reply")
//	}
//	if want := "Вы уже зарегистрированы, ваши данные:"; reply[:len(want)] != want {
//		t.Fatalf("unexpected reply: %q", reply)
//	}
//}
//
//func TestHandleMessage_UserNotFound(t *testing.T) {
//	tg := &fakeTgUserRepo{
//		byIDFn: func(ctx context.Context, userID int64) (domain.TgUserModel, error) {
//			return domain.TgUserModel{}, errors.New("db error")
//		},
//	}
//	svc := newTestService(&fakeSessionStore{}, tg, &fakeRegisteredUserRepo{})
//	ctx := context.Background()
//
//	_, err := svc.HandleMessage(ctx, 1, "msg")
//	if err == nil {
//		t.Fatalf("expected error, got nil")
//	}
//}
//
//func TestHandleMessage_UserAlreadyRegistered(t *testing.T) {
//	tg := &fakeTgUserRepo{
//		byIDFn: func(ctx context.Context, userID int64) (domain.TgUserModel, error) {
//			return domain.TgUserModel{ID: userID, IsRegistered: true}, nil
//		},
//	}
//	svc := newTestService(&fakeSessionStore{}, tg, &fakeRegisteredUserRepo{})
//	ctx := context.Background()
//
//	reply, err := svc.HandleMessage(ctx, 1, "msg")
//	if err != nil {
//		t.Fatalf("unexpected error: %v", err)
//	}
//	if reply != "Вы уже зарегистрированы" {
//		t.Fatalf("unexpected reply: %q", reply)
//	}
//}
//
//func TestHandleMessage_NoSession(t *testing.T) {
//	tg := &fakeTgUserRepo{
//		byIDFn: func(ctx context.Context, userID int64) (domain.TgUserModel, error) {
//			return domain.TgUserModel{ID: userID, IsRegistered: false}, nil
//		},
//	}
//	ss := &fakeSessionStore{
//		getFn: func(ctx context.Context, userID int64) (domain.RegSessionModel, error) {
//			return domain.RegSessionModel{}, apperrors.ErrSessionDoesNotExist
//		},
//	}
//	svc := newTestService(ss, tg, &fakeRegisteredUserRepo{})
//	ctx := context.Background()
//
//	reply, err := svc.HandleMessage(ctx, 1, "msg")
//	if err == nil {
//		t.Fatalf("expected error, got nil")
//	}
//	if reply != "Нераспознанная команда, введите /start для начала регистрации" {
//		t.Fatalf("unexpected reply: %q", reply)
//	}
//}
//
//func TestHandleMessage_RouteToFullName(t *testing.T) {
//	called := false
//
//	tg := &fakeTgUserRepo{
//		byIDFn: func(ctx context.Context, userID int64) (domain.TgUserModel, error) {
//			return domain.TgUserModel{ID: userID, IsRegistered: false}, nil
//		},
//	}
//	ss := &fakeSessionStore{
//		getFn: func(ctx context.Context, userID int64) (domain.RegSessionModel, error) {
//			return domain.RegSessionModel{
//				State:    domain.StateRegFullName,
//				Username: "user",
//			}, nil
//		},
//		updateFn: func(ctx context.Context, userID int64, session domain.RegSessionModel) error {
//			called = true
//			if session.FullName != "Name" {
//				t.Fatalf("unexpected full name: %s", session.FullName)
//			}
//			if session.State != domain.StateRegPhone {
//				t.Fatalf("expected state phone, got %v", session.State)
//			}
//			return nil
//		},
//	}
//	svc := newTestService(ss, tg, &fakeRegisteredUserRepo{})
//	ctx := context.Background()
//
//	reply, err := svc.HandleMessage(ctx, 1, "Name")
//	if err != nil {
//		t.Fatalf("unexpected error: %v", err)
//	}
//	if !called {
//		t.Fatalf("expected Update to be called")
//	}
//	if reply != "Введите номер телефона" {
//		t.Fatalf("unexpected reply: %q", reply)
//	}
//}
//
//func TestHandleMessage_RouteToPhone_InvalidPhone(t *testing.T) {
//	tg := &fakeTgUserRepo{
//		byIDFn: func(ctx context.Context, userID int64) (domain.TgUserModel, error) {
//			return domain.TgUserModel{ID: userID, IsRegistered: false}, nil
//		},
//	}
//	ss := &fakeSessionStore{
//		getFn: func(ctx context.Context, userID int64) (domain.RegSessionModel, error) {
//			return domain.RegSessionModel{
//				State:    domain.StateRegPhone,
//				Username: "user",
//				FullName: "Name",
//			}, nil
//		},
//	}
//	svc := newTestService(ss, tg, &fakeRegisteredUserRepo{})
//	ctx := context.Background()
//
//	reply, err := svc.HandleMessage(ctx, 1, "12345")
//	if err != nil {
//		t.Fatalf("unexpected error: %v", err)
//	}
//	if reply != "Неверный формат записи номера телефона, попробуйте еще раз" {
//		t.Fatalf("unexpected reply: %q", reply)
//	}
//}
//
//func TestHandleMessage_RouteToPhone_ValidPhone(t *testing.T) {
//	updated := false
//
//	tg := &fakeTgUserRepo{
//		byIDFn: func(ctx context.Context, userID int64) (domain.TgUserModel, error) {
//			return domain.TgUserModel{ID: userID, IsRegistered: false}, nil
//		},
//	}
//	ss := &fakeSessionStore{
//		getFn: func(ctx context.Context, userID int64) (domain.RegSessionModel, error) {
//			return domain.RegSessionModel{
//				State:    domain.StateRegPhone,
//				Username: "user",
//				FullName: "Name",
//			}, nil
//		},
//		updateFn: func(ctx context.Context, userID int64, session domain.RegSessionModel) error {
//			updated = true
//			if session.Phone != "+1234567890" {
//				t.Fatalf("unexpected phone: %s", session.Phone)
//			}
//			if session.State != domain.StateRegEmail {
//				t.Fatalf("expected state email, got %v", session.State)
//			}
//			return nil
//		},
//	}
//	svc := newTestService(ss, tg, &fakeRegisteredUserRepo{})
//	ctx := context.Background()
//
//	reply, err := svc.HandleMessage(ctx, 1, "+1234567890")
//	if err != nil {
//		t.Fatalf("unexpected error: %v", err)
//	}
//	if !updated {
//		t.Fatalf("expected Update to be called")
//	}
//	if reply != "Введите email" {
//		t.Fatalf("unexpected reply: %q", reply)
//	}
//}
//
//func TestHandleMessage_RouteToEmail_InvalidEmail(t *testing.T) {
//	tg := &fakeTgUserRepo{
//		byIDFn: func(ctx context.Context, userID int64) (domain.TgUserModel, error) {
//			return domain.TgUserModel{ID: userID, IsRegistered: false}, nil
//		},
//	}
//	ss := &fakeSessionStore{
//		getFn: func(ctx context.Context, userID int64) (domain.RegSessionModel, error) {
//			return domain.RegSessionModel{
//				State:    domain.StateRegEmail,
//				Username: "user",
//				FullName: "Name",
//				Phone:    "+1234567890",
//			}, nil
//		},
//	}
//	svc := newTestService(ss, tg, &fakeRegisteredUserRepo{})
//	ctx := context.Background()
//
//	reply, err := svc.HandleMessage(ctx, 1, "bad-email")
//	if err != nil {
//		t.Fatalf("unexpected error: %v", err)
//	}
//	if reply != "Неверный формат записи email, попробуйте ещё раз" {
//		t.Fatalf("unexpected reply: %q", reply)
//	}
//}
//
//func TestHandleMessage_RouteToEmail_Success(t *testing.T) {
//	var created domain.RegisteredUserModel
//	var updatedTg domain.TgUserModel
//	deletedSession := false
//
//	tg := &fakeTgUserRepo{
//		byIDFn: func(ctx context.Context, userID int64) (domain.TgUserModel, error) {
//			return domain.TgUserModel{ID: userID, IsRegistered: false}, nil
//		},
//		updateFn: func(ctx context.Context, user domain.TgUserModel) error {
//			updatedTg = user
//			return nil
//		},
//	}
//	ss := &fakeSessionStore{
//		getFn: func(ctx context.Context, userID int64) (domain.RegSessionModel, error) {
//			return domain.RegSessionModel{
//				State:    domain.StateRegEmail,
//				Username: "user",
//				FullName: "Name",
//				Phone:    "+1234567890",
//			}, nil
//		},
//		deleteFn: func(ctx context.Context, userID int64) error {
//			deletedSession = true
//			return nil
//		},
//	}
//	regRepo := &fakeRegisteredUserRepo{
//		createFn: func(ctx context.Context, userModel domain.RegisteredUserModel) error {
//			created = userModel
//			return nil
//		},
//	}
//	svc := newTestService(ss, tg, regRepo)
//	ctx := context.Background()
//
//	reply, err := svc.HandleMessage(ctx, 1, "test@example.com")
//	if err != nil {
//		t.Fatalf("unexpected error: %v", err)
//	}
//	if created.ID != 1 ||
//		created.Username != "user" ||
//		created.FullName != "Name" ||
//		created.Phone != "+1234567890" ||
//		created.Email != "test@example.com" {
//		t.Fatalf("unexpected registered user: %+v", created)
//	}
//	if !updatedTg.IsRegistered || updatedTg.ID != 1 {
//		t.Fatalf("unexpected tg user: %+v", updatedTg)
//	}
//	if !deletedSession {
//		t.Fatalf("expected session to be deleted")
//	}
//	if reply == "" {
//		t.Fatalf("expected non-empty reply")
//	}
//}
