using System.ComponentModel.DataAnnotations.Schema;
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

        public Client FindAll()
        {
            using(var conn = database.GetConnection())
            {
                string query = "SELECT * FROM Client ORDER BY id_client";

                using(NpgsqlCommand cmd = new NpgsqlCommand(query, conn)){return null;}
            }
        }

        public void DeleteById(long id){return;}

        public Client UpdateClient(Client client){return null;}
    }
}