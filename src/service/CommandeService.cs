using clientify.src.model;
using Npgsql;

namespace clientify.src.service
{
    public class CommandeService{
        private readonly Database database = new Database();
        public void CreateCommand(Commande commande)
        {
            using(var conn = database.GetConnection)
            {
                string query = "INSERT INTO Commande(numero, produit, quantite, tva, prix, nom_client, adresse, date) VALUES(@Numero, @Produit, @Quantite, @TVA, @Prix, @Nom, @Adresse, @Date) RETURNING id_commande";

                using(NpsqlCommand cmd = new NpsqlCommand(query, conn))
                {
                    cmd.Parameters.AddWithValue("@Numero", commande.Numero);
                    cmd.Parameters.AddWithValue("@Produit", commande.Produit);
                    cmd.Parameters.AddWithValue("@Quantite", commande.Quantite);
                    cmd.Parameters.AddWithValue("@TVA", commande.TVA);
                    cmd.Parameters.AddWithValue("@Prix", commande.Prix);
                    cmd.Parameters.AddWithValue("@Nom", commande.Nom);
                    cmd.Parameters.AddWithValue("@Adresse", commande.Adresse);
                    cmd.Parameters.AddWithValue("@Date", commande.Date);
                    if (result == null || result == DBNull.Value)
                    {
                        return null;
                    }

                    long id = Convert.ToInt64(result)
;                    return new Commande(id, commande.Numero, commande.Produit, commande.Quantite, commande.TVA, commande.Prix, commande.Nom, commande.Adresse, commande.Date);
                }
            }
        }

        public List<Commande> FindAll()
        {
            var commands = new List<Commande>();

            using(var conn = database.GetConnection())
            {
                string query = "SELECT * FROM Command ORDER BY id_command";

                using(NpgsqlCommand cmd = new NpgsqlCommand(query, conn))
                {
                    var reader = cmd.ExecuteReader();

                    while (reader.Read)
                    {
                        int id_ = reader.GetOrdinal("id_command");
                        long id = !reader.IsDBNull(id_) ? reader.GetInt64(id_): 0L;
                        int numero = reader.GetOrdinal("numero");
                        string produit = reader["numero"]?.ToString() ?? "";
                        int quantite = reader.GetOrdinal("quantite");
                        string tva = reader["tva"]?.ToString() ?? "";
                        string prix = reader["prix"]?.ToString() ?? "";
                        string nom = reader["nom_client"]?.ToString() ?? "";
                        string adresse = reader["adresse"]?.ToString() ?? "";
                        string date = reader["date"]?.ToString() ?? "";

                        var commande = new Commande();
                        commands.Add(commande);
                    }
                    return commands;
                }
            }
        }
    }
}