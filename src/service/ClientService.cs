using clientify.src.model;
using Npgsql;

namespace clientify.src.service
{
    public class ClientService{
        private readonly Database database = new Database();

        public Client CreateClient(Client client)
        {
            using( var conn = database.GetConnection())
            {
                string query = "INSERT INTO Client(nom, prenom, numero, email, adresse, ville, code_postal) VALUES(@Nom, @Prenom, @Numero, @Email, @Adresse, @Ville, @CodePostal) RETURNING id_client";

                using(NpgsqlCommand cmd = new NpgsqlCommand(query, conn))
                {
                    cmd.Parameters.AddWithValue("@Nom", client.Nom);
                    cmd.Parameters.AddWithValue("@Prenom", client.Prenom);
                    cmd.Parameters.AddWithValue("@Numero", client.Numero);
                    cmd.Parameters.AddWithValue("@Email", client.Email);
                    cmd.Parameters.AddWithValue("@Adresse", client.Adresse);
                    cmd.Parameters.AddWithValue("@Ville", client.Ville);
                    cmd.Parameters.AddWithValue("@CodePostal", client.Code_postal);
                    var result = cmd.ExecuteScalar();

                    if (result == null || result == DBNull.Value)
                    {
                        return null;
                    }

                    long id = Convert.ToInt64(result)
;                    return new Client(id, client.Nom, client.Prenom, client.Numero, client.Email, client.Adresse, client.Ville, client.Code_postal);
                }
            }
        }

        public List<Client> FindAll()
        {
            var clients = new List<Client>();

            using(var conn = database.GetConnection())
            {
                string query = "SELECT * FROM Client ORDER BY id_client";

                using(NpgsqlCommand cmd = new NpgsqlCommand(query, conn)){
                    var reader = cmd.ExecuteReader();

                    while (reader.Read())
                    {
                        int id_ = reader.GetOrdinal("id_client");
                        long id = !reader.IsDBNull(id_) ? reader.GetInt64(id_): 0L;
                        string nom = reader["nom"]?.ToString() ?? "";
                        string prenom = reader["prenom"]?.ToString() ?? "";
                        string numero = reader["numero"]?.ToString() ?? "";
                        string email = reader["email"]?.ToString() ?? "";
                        string adresse = reader["adresse"]?.ToString() ?? "";
                        string ville = reader["ville"]?.ToString() ?? "";
                        string code_postal = reader["code_postal"]?.ToString() ?? "";

                        var client = new Client(id, nom, prenom, numero, email, adresse, ville, code_postal);
                        clients.Add(client);
                    }
                    return clients;
                }
            }
        }

        public void DeleteById(long id){
            using(var conn = database.GetConnection())
            {
                string query = "DELETE FROM Client where id_client = @Id";

                using(NpgsqlCommand cmd = new NpgsqlCommand(query, conn))
                {
                    cmd.Parameters.AddWithValue("@Id", id);
                    cmd.ExecuteNonQuery();
                }
            }
        }

        public Client UpdateClient(Client client){
            using(var conn = database.GetConnection())
            {
                string query = "UPDATE Client Set nom = @nom, prenom = @prenom, numero = @numero, email = @email, adresse = @adresse, ville = @ville, code_postal = @code_postal WHERE id_client = @id RETURNING id_client";

                NpgsqlCommand cmd = new NpgsqlCommand(query, conn);
                cmd.Parameters.AddWithValue("@id", client.Id);
                cmd.Parameters.AddWithValue("@nom", client.Nom);
                cmd.Parameters.AddWithValue("@prenom", client.Prenom);
                cmd.Parameters.AddWithValue("@numero", client.Numero);
                cmd.Parameters.AddWithValue("@email", client.Email);
                cmd.Parameters.AddWithValue("@adresse", client.Adresse);
                cmd.Parameters.AddWithValue("@ville", client.Ville);
                cmd.Parameters.AddWithValue("@code_postal", client.Code_postal);
                var result = cmd.ExecuteScalar();

                long id = Convert.ToInt64(result);
                return new Client(id, client.Nom, client.Prenom, client.Numero, client.Email, client.Adresse, client.Ville, client.Code_postal);
            }
        }
    }
}