package main

import (
	"botmanager/configs"
	"botmanager/internal/repository"
	"botmanager/internal/service"
	"botmanager/internal/transport"
)

// telebot "gopkg.in/telebot.v4"

func main() {
	configs.Init()
	cfgPool := configs.NewConfigPool()
	cfgPostgres, _ := configs.NewConfig()
	pool, _ := repository.NewConnectionPool(cfgPostgres, cfgPool)
	rep := repository.NewRepository(pool)
	serv := service.NewService(rep)
	bot, _ := transport.NewBot(serv)
	bot.RegisterHandlers()

	bot.Start()
	// fmt.Println(rep.CompleteRegistration(context.Background(), &models.UserDTO{User_id: 342342, Username: "fdsfsdfs"}))
	// fmt.Println(rep.CompleteRegistration(context.Background(), &models.UserDTO{User_id: 342342, Username: "fdf", Full_name: "fsfds", Company: "fdfd424"}))
	// fmt.Println(rep.CompleteRegistration(context.Background(), &models.UserDTO{User_id: 342342, Username: "fdf", Full_name: "fsfds", Company: "123", Position: "dffsf", Phone: "fdsfsdf"}))
	// fmt.Println(rep.GetAllFreeRequests(context.Background()))
	// fmt.Println(rep.CreateManager(context.Background(), &models.ManagerDTO{User_id: 342342, Username: "fdsfsdfs", Is_active: true}))
	// fmt.Println(rep.CreateManager(context.Background(), &models.ManagerDTO{User_id: 342342, Username: "fdsfsdfs", Is_active: false}))
	// pref := telebot.Settings{
	// 	Token: "6786129318:AAFR04NLAhftGbeqqmIchMR35nB-791DQyI",
	// 	Poller: &telebot.LongPoller{
	// 		Timeout: 10 * time.Second,
	// 	},
	// }

	// b, err := telebot.NewBot(pref)
	// if err != nil {
	// 	log.Fatal(err)
	// 	return
	// }

	// btnRegister := telebot.InlineButton{Unique: "register_btn", Text: "Начать регистрацию"}

	// inlineKeys := [][]telebot.InlineButton{
	// 	{btnRegister},
	// }

	// b.Handle("/start", func(c telebot.Context) error {
	// 	menu := &telebot.ReplyMarkup{
	// 		InlineKeyboard: inlineKeys,
	// 		ResizeKeyboard: true,
	// 	}
	// 	return c.Send("Привет! Давай пройдем регистрацию", menu)
	// })

	// b.Handle(&btnRegister, func(c telebot.Context) error {
	// 	// Убираем кнопки после нажатия (опционально)
	// 	b.Edit(c.Message(), "Регистрация начата! ✍️", &telebot.ReplyMarkup{
	// 		InlineKeyboard: [][]telebot.InlineButton{}, // Пустая клавиатура
	// 	})

	// 	return c.Send("Как тебя зовут?")
	// })

	// b.Start()
}
