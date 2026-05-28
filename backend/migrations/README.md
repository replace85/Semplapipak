# Migrations

Local development uses GORM `AutoMigrate` at server startup so the app can run end to end quickly against PostgreSQL.

For production, replace startup auto-migration with explicit versioned migrations using a tool such as `golang-migrate` or Atlas. Keep migration files reviewed, irreversible data changes documented, and database credentials supplied through the deployment environment.
