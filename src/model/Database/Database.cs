using Npgsql;
using clientify.Config;

public class Database
{
    private readonly string _connectionString;

    public Database()
    {
        var cfg = ConfigLoader.Load();

        _connectionString =
            $"Host={cfg.Server},{cfg.Port};Database={cfg.Database};Username={cfg.User};Password={cfg.Password};SSL Mode=Disable;";
    }

    public NpgsqlConnection GetConnection()
    {
        var conn = new NpgsqlConnection(_connectionString);
        conn.Open();
        return conn;
    }
}