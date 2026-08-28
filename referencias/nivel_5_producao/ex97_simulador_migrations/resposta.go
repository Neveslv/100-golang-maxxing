package referencia

type Migration func() error

func ExecutarMigrations(migrations []Migration) error {
	for _, migration := range migrations {
		if err := migration(); err != nil {
			return err
		}
	}
	return nil
}
