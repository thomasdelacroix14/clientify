using clientify.src.model;
using Npgsql;
using clientify.security;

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