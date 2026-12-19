using clientify.src.model;
using Npgsql;

namespace clientify.src.service
{
    public class CommandeService{
        private readonly Database database = new Database();
        public Commande CreateCommand(Commande commande)
        {
            using(var conn = database.GetConnection())
            {
                string query = "INSERT INTO Commande(numero, produit, quantite, tva, prix, nom_client, adresse, ville, code_postal, date) VALUES(@Numero, @Produit, @Quantite, @TVA, @Prix, @Nom, @Adresse, @Ville, @Code_postal, @Date) RETURNING id_command";

                using(NpgsqlCommand cmd = new NpgsqlCommand(query, conn))
                {
                    cmd.Parameters.AddWithValue("@Numero", commande.Numero);
                    cmd.Parameters.AddWithValue("@Produit", commande.Produit);
                    cmd.Parameters.AddWithValue("@Quantite", commande.Quantite);
                    cmd.Parameters.AddWithValue("@TVA", commande.TVA);
                    cmd.Parameters.AddWithValue("@Prix", commande.Prix);
                    cmd.Parameters.AddWithValue("@Nom", commande.Nom);
                    cmd.Parameters.AddWithValue("@Adresse", commande.Adresse);
                    cmd.Parameters.AddWithValue("@Ville", commande.Ville);
                    cmd.Parameters.AddWithValue("@Code_postal", commande.Code_postal);
                    cmd.Parameters.AddWithValue("@Date", commande.Date);
                    var result = cmd.ExecuteScalar();

                    if (result == null || result == DBNull.Value)
                    {
                        return null;
                    }

                    long id = Convert.ToInt64(result)
;                   return new Commande(id, commande.Numero, commande.Produit, commande.Quantite, commande.TVA, commande.Prix, commande.Nom, commande.Adresse, commande.Ville, commande.Code_postal, commande.Date);
                }
            }
        }

        public List<Commande> FindAll()
        {
            var commands = new List<Commande>();

            using(var conn = database.GetConnection())
            {
                string query = "SELECT * FROM Commande ORDER BY id_command";

                using(NpgsqlCommand cmd = new NpgsqlCommand(query, conn))
                {
                    var reader = cmd.ExecuteReader();

                    while (reader.Read())
                    {
                        int id_ = reader.GetOrdinal("id_command");
                        long id = !reader.IsDBNull(id_) ? reader.GetInt64(id_): 0L;
                        string numero = reader["numero"]?.ToString() ?? "";
                        string produit = reader["produit"]?.ToString() ?? "";
                        string quantite = reader["quantite"]?.ToString() ?? "";
                        string tva = reader["tva"]?.ToString() ?? "";
                        string prix = reader["prix"]?.ToString() ?? "";
                        string nom = reader["nom_client"]?.ToString() ?? "";
                        string adresse = reader["adresse"]?.ToString() ?? "";
                        string ville = reader["ville"]?.ToString() ?? "";
                        string code_postal = reader["code_postal"]?.ToString() ?? "";
                        string date = reader["date"]?.ToString() ?? "";

                        var commande = new Commande(id, numero, produit, quantite, tva, prix, nom, adresse, ville, code_postal, date);
                        commands.Add(commande);
                    }
                    return commands;
                }
            }
        }

        public void DeleteById(long id){
            using(var conn = database.GetConnection())
            {
                string query = "DELETE FROM Commande where id_command = @Id";

                using(NpgsqlCommand cmd = new NpgsqlCommand(query, conn))
                {
                    cmd.Parameters.AddWithValue("@Id", id);
                    cmd.ExecuteNonQuery();
                }
            }
        }
    }
}