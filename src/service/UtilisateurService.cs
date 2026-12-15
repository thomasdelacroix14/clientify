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
        public Utilisateur? CreateUser(Utilisateur user)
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
                    var result = cmd.ExecuteScalar();

                    if (result == null || result == DBNull.Value)
                    {
                        return null;
                    }

                    long id = Convert.ToInt64(result);
                    return new Utilisateur(id, user.Email, hashed);
                }
            }
        }

        public async Task<Utilisateur?> Login(Utilisateur user)
        {
            var encoder = new PasswordEncoder();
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

            bool verified = encoder.Verify(password, user.Password);
            if(user.Email == email && verified){
                return new Utilisateur(id, email, password);
            }
            else{
                return null;
            } 
        }

        public async Task<Utilisateur?> GetUtilisateur(string email){
            using(var conn = database.GetConnection())
            {
                string query = "SELECT * FROM Utilisateur WHERE email = @email";

                NpgsqlCommand cmd = new NpgsqlCommand(query, conn);
                cmd.Parameters.AddWithValue("@email", email);

                await using var reader = await cmd.ExecuteReaderAsync();
                if (!await reader.ReadAsync())
                {
                    return null;
                }

                long id = reader.GetInt64(reader.GetOrdinal("id_user"));
                string email_found = reader.GetString(reader.GetOrdinal("email"));
                string password = reader.GetString(reader.GetOrdinal("password"));

                return new Utilisateur(id, email_found, password);
            }
        }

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

        public Utilisateur UpdatePasswordForgotten(Utilisateur user)
        {
            var encoder = new PasswordEncoder();
            string hashed = encoder.Encode(user.Password);

            using(var conn = database.GetConnection())
            {
                string query = "UPDATE Utilisateur SET password = @password WHERE email = @email RETURNING id_user";

                NpgsqlCommand cmd = new NpgsqlCommand(query, conn);
                cmd.Parameters.AddWithValue("@email", user.Email);
                cmd.Parameters.AddWithValue("@password", hashed);
                var result = cmd.ExecuteScalar();

                long id = Convert.ToInt64(result);
                return new Utilisateur(id, user.Email, hashed);
            }
        }
    }
}