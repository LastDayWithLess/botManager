package service

import (
	"botmanager/internal/repository"
	"botmanager/models"
	"context"
	"fmt"
)

const (
	StepName int = iota
	StepCompany
	StepPosition
	StepPhone
	StepComplete
)

var stepMessages = map[int]string{
	StepName:     "У вас уже есть активная регистрация! Введите ФИО",
	StepCompany:  "У вас уже есть активная регистрация! Введите компанию",
	StepPosition: "У вас уже есть активная регистрация! Введите должность",
	StepPhone:    "У вас уже есть активная регистрация! Введите номер",
}

type Service struct {
	repo *repository.Repository
}

type MessageInfo struct {
	Message      string
	KeyboardType string
	KeyboardText string
}

func NewService(repo *repository.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateContextBot(ctx context.Context, userID int64, messageID int) error {
	return s.repo.CreateContext(ctx, userID, messageID)
}

func (s *Service) GetContextBot(ctx context.Context, userID int64) (int, error) {
	return s.repo.GetContext(ctx, userID)
}

func (s *Service) IsManager(ctx context.Context, userID int64) (bool, error) {
	isManager, err := s.repo.IsManager(ctx, userID)
	if err != nil {
		// log
		return false, fmt.Errorf("error check manager: %w", err)
	}

	return isManager, err
}

func (r *Service) ExistsUser(ctx context.Context, userID int64) (bool, error) {
	user, err := r.repo.ExistsUser(ctx, userID)
	if err != nil {
		// log
		return false, fmt.Errorf("error check user: %w", err)
	}

	return user, err
}

func (s *Service) CallbackProcessing(ctx context.Context, userID int64, username string) (*MessageInfo, error) {
	regState, err := s.repo.GetRegistrationStates(ctx, userID)
	if err != nil {
		// логги
		return nil, err
	}

	if regState == nil {
		regState := &models.RegistrationStates{UserID: userID, Username: username, State: StepName}
		_, err := s.repo.CompleteRegistration(ctx, regState)
		if err != nil {
			// логги
			return nil, err
		}

		return &MessageInfo{
			Message:      "Шаг 1 из 4: Введите ваше ФИО:",
			KeyboardType: "",
			KeyboardText: "",
		}, nil
	}

	return &MessageInfo{
		Message:      stepMessages[regState.State],
		KeyboardType: "",
		KeyboardText: "",
	}, nil

}

func (s *Service) TextProcessing(ctx context.Context, userID int64, text string) (*MessageInfo, error) {
	regState, err := s.repo.GetRegistrationStates(ctx, userID)
	if err != nil {
		// логги
		return nil, err
	}

	switch regState.State {
	case StepName:
		return s.saveName(ctx, regState, text)
	case StepCompany:
		return s.saveCompany(ctx, regState, text)
	case StepPosition:
		return s.savePosition(ctx, regState, text)
	case StepPhone:
		return s.savePhone(ctx, regState, text)
	default:
		return &MessageInfo{
			Message:      "Неправильный порядок. Начните заново с /start",
			KeyboardType: "",
			KeyboardText: "",
		}, nil
	}
}

func (s *Service) saveName(ctx context.Context, regState *models.RegistrationStates, name string) (*MessageInfo, error) {
	if len(name) < 3 || len(name) > 100 {
		return &MessageInfo{
			Message:      "Имя должа иметь от 3 до 100 символов",
			KeyboardType: "",
			KeyboardText: "",
		}, nil
	}

	result := &models.RegistrationStates{UserID: regState.UserID, State: StepCompany,
		Username: regState.Username, FullName: name}

	_, err := s.repo.CompleteRegistration(ctx, result)
	if err != nil {
		// log
		return nil, err
	}

	return &MessageInfo{
		Message:      "Шаг 2 из 4: Введите вашу компанию:",
		KeyboardType: "",
		KeyboardText: "",
	}, nil
}

func (s *Service) saveCompany(ctx context.Context, regState *models.RegistrationStates, company string) (*MessageInfo, error) {
	if len(company) < 3 || len(company) > 100 {
		return &MessageInfo{
			Message:      "Компания должна иметь от 3 до 100 символов",
			KeyboardType: "",
			KeyboardText: "",
		}, nil
	}

	result := &models.RegistrationStates{UserID: regState.UserID, State: StepPosition,
		Username: regState.Username, FullName: regState.FullName, Company: company}

	_, err := s.repo.CompleteRegistration(ctx, result)
	if err != nil {
		// log
		return nil, err
	}

	return &MessageInfo{
		Message:      "Шаг 3 из 4: Введите вашу должность:",
		KeyboardType: "",
		KeyboardText: "",
	}, nil
}

func (s *Service) savePosition(ctx context.Context, regState *models.RegistrationStates, position string) (*MessageInfo, error) {
	if len(position) < 3 || len(position) > 50 {
		return &MessageInfo{
			Message:      "Должность должна иметь от 3 до 50 символов",
			KeyboardType: "",
			KeyboardText: "",
		}, nil
	}

	result := &models.RegistrationStates{UserID: regState.UserID, State: StepPhone,
		Username: regState.Username, FullName: regState.FullName, Company: regState.Company, Position: position}

	_, err := s.repo.CompleteRegistration(ctx, result)
	if err != nil {
		// log
		return nil, err
	}

	return &MessageInfo{
		Message:      "Шаг 4 из 4: Введите ваш телефон:",
		KeyboardType: "reply",
		KeyboardText: "Отправить номер",
	}, nil
}

func (s *Service) savePhone(ctx context.Context, regState *models.RegistrationStates, phone string) (*MessageInfo, error) {
	if len(phone) < 5 || len(phone) > 12 {
		return &MessageInfo{
			Message:      "Телефон должн иметь от 5 до 12 символов",
			KeyboardType: "",
			KeyboardText: "",
		}, nil
	}

	result := &models.RegistrationStates{UserID: regState.UserID, State: StepComplete,
		Username: regState.Username, FullName: regState.FullName, Company: regState.Company, Position: regState.Position, Phone: phone}

	_, err := s.repo.CompleteRegistration(ctx, result)
	if err != nil {
		// log
		return nil, err
	}

	return &MessageInfo{
		Message:      "Вы прошли регистрацию",
		KeyboardType: "remove",
		KeyboardText: "",
	}, nil
}
