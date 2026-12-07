using clientify.src.model;
using Npgsql;
using clientify.security;
using System.ComponentModel.DataAnnotations;
using System.Runtime.InteropServices;
using System.Data.Common;

namespace clientify.src.service
{
    public class UtilisateurService
    {
        private readonly Database database = new Database();
        public Utilisateur CreateUser(Utilisateur user)
        {
            var encoder = new PasswordEncoder();
            string hashed = encoder.Encode(user.Password);

            using(var conn  = database.GetConnection())
            {
                string query = "INSERT INTO Utilisateur(email, password) VALUES(@Email, @Password) RETURNING id_user";

                using(NpgsqlCommand cmd = new NpgsqlCommand(query, conn))
                {
                    cmd.Parameters.AddWithValue("@Email", user.Email);
                    cmd.Parameters.AddWithValue("@Password", hashed);
                    cmd.ExecuteNonQuery();
                }
            }
            return null;
        }

        public async Task<Utilisateur?> Login(Utilisateur user)
        {
            var encoder = new PasswordEncoder();
            string hashed = encoder.Encode(user.Password);
            long id = 0;
            string email = string.Empty;
            string password = string.Empty;

            using(var conn = database.GetConnection())
            {
                string query = "SELECT * FROM Utilisateur WHERE email = @email";

                NpgsqlCommand cmd = new NpgsqlCommand(query, conn);
                cmd.Parameters.AddWithValue("@email", user.Email);

                await using var reader = await cmd.ExecuteReaderAsync();
                if (!await reader.ReadAsync())
                {
                    return null;
                }

                id = reader.GetInt64(reader.GetOrdinal("id_user"));
                email = reader.GetString(reader.GetOrdinal("email"));
                password = reader.GetString(reader.GetOrdinal("password"));
            }

            if(user.Email == email && hashed == password){
                return new Utilisateur(id, email, password);
            }
            else{
                return null;
            } 
        }

        public Utilisateur getUtilisateur(){return null;}

        public void DeleteUserById(long id)
        {
            using(var conn = database.GetConnection())
            {
                string query = "DELETE FROM Utilisateur where id_user = @Id";

                using(NpgsqlCommand cmd = new NpgsqlCommand(query, conn))
                {
                    cmd.Parameters.AddWithValue("@Id", id);
                    cmd.ExecuteNonQuery();
                }
            }
        }
    }
}