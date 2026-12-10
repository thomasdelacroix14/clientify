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
                    cmd.ExecuteScalar();
                }
            }
            return null;
        }

        public void DeleteById(long id){return;}

        public Client UpdateClientNumero(string numero){return null;}

        public Client UpdateClientAddress(string adresse){return null;}

        public Client UpdateClientCity(string ville){return null;}

        public Client UpdateClientCodePostal(int code_postal){return null;}

        public Client UpdateClientEmail(string email){return null;}

        public Client FindByLastname(){return null;}

        public Client FindAll(){return null;}
    }
}