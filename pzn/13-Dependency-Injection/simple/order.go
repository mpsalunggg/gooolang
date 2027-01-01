package simple

type DatabaseClient struct {
	Config *DatabaseConfig
}

func NewDatabaseClient(config *DatabaseConfig) *DatabaseClient {
	return &DatabaseClient{Config: config}
}

type Mailer struct {
	Config *MailConfig
}

func NewMailer(config *MailConfig) *Mailer {
	return &Mailer{Config: config}
}

type OrderService struct {
	Database *DatabaseClient
	Mailer   *Mailer
}

func NewOrderService(database *DatabaseClient, mailer *Mailer) *OrderService {
	return &OrderService{Database: database, Mailer: mailer}
}
