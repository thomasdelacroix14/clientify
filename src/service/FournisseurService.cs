using clientify.src.model;
using Npgsql;

namespace clientify.src.service
{
    public class FournisseurService
    {
        private readonly Database database = new Database();

        public Fournisseur CreateSupplier(Fournisseur fournisseur)
        {
            using( var conn = database.GetConnection())
            {
                string query = "INSERT INTO Fournisseur(nom, numero, email, produit, quantite, prix) VALUES(@Nom, @Numero, @Email, @Produit, @Quantite, @Prix) RETURNING id_supplier";

                using(NpgsqlCommand cmd = new NpgsqlCommand(query, conn))
                {
                    cmd.Parameters.AddWithValue("@Nom", fournisseur.Nom);
                    cmd.Parameters.AddWithValue("@Numero", fournisseur.Numero);
                    cmd.Parameters.AddWithValue("@Email", fournisseur.Email);
                    cmd.Parameters.AddWithValue("@Produit", fournisseur.Produit);
                    cmd.Parameters.AddWithValue("@Quantite", fournisseur.Quantite);
                    cmd.Parameters.AddWithValue("@Prix", fournisseur.Prix);
                    var result = cmd.ExecuteScalar();

                    if (result == null || result == DBNull.Value)
                    {
                        return null;
                    }

                    long id = Convert.ToInt64(result)
;                    return new Fournisseur(id, fournisseur.Nom, fournisseur.Numero, fournisseur.Email, fournisseur.Produit, fournisseur.Quantite, fournisseur.Prix);
                }
            }
        }

        public List<Fournisseur> FindAll()
        {
            var fournisseurs = new List<Fournisseur>();

            using(var conn = database.GetConnection())
            {
                string query = "SELECT * FROM Fournisseur ORDER BY id_supplier";

                using(NpgsqlCommand cmd = new NpgsqlCommand(query, conn)){
                    var reader = cmd.ExecuteReader();

                    while (reader.Read())
                    {
                        int id_ = reader.GetOrdinal("id_supplier");
                        long id = !reader.IsDBNull(id_) ? reader.GetInt64(id_): 0L;
                        string nom = reader["nom"]?.ToString() ?? "";
                        string numero = reader["numero"]?.ToString() ?? "";
                        string email = reader["email"]?.ToString() ?? "";
                        string produit = reader["produit"]?.ToString() ?? "";
                        string quantite = reader["quantite"]?.ToString() ?? "";
                        string prix = reader["prix"]?.ToString() ?? "";

                        var fournisseur = new Fournisseur(id, nom, numero, email, produit, quantite, prix);
                        fournisseurs.Add(fournisseur);
                    }
                    return fournisseurs;
                }
            }
        }

        public void DeleteById(long id){}

        public Fournisseur UpdateSupplier(Fournisseur fournisseur){return null;}
    }
}