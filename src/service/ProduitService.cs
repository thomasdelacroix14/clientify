using clientify.src.model;
using Npgsql;

namespace clientify.src.service
{
    public class ProduitService
    {
        private readonly Database database = new Database();

        public Produit CreateProduct(Produit produit)
        {
            using(var conn = database.GetConnection())
            {
                string query = "INSERT INTO Produit(nom, quantite, nom_fournisseur) VALUES(@Nom, @Quantite, @Nom_fournisseur) RETURNING id_produit";

                using(NpgsqlCommand cmd = new NpgsqlCommand(query, conn))
                {
                    cmd.Parameters.AddWithValue("@Nom", produit.Nom);
                    cmd.Parameters.AddWithValue("@Quantite", produit.Quantite);
                    cmd.Parameters.AddWithValue("@Nom_fournisseur", produit.Nom_fournisseur);
                    var result = cmd.ExecuteScalar();

                    if (result == null || result == DBNull.Value)
                    {
                        return null;
                    }

                    long id = Convert.ToInt64(result)
;                   return new Produit(id, produit.Nom, produit.Quantite, produit.Nom_fournisseur);
                }
            }
        }

        public List<Produit> FindAll()
        {
            var produits = new List<Produit>();

            using(var conn = database.GetConnection())
            {
                string query = "SELECT * FROM Produit ORDER BY id_produit";

                using(NpgsqlCommand cmd = new NpgsqlCommand(query, conn))
                {
                    var reader = cmd.ExecuteReader();

                    while (reader.Read())
                    {
                        int id_ = reader.GetOrdinal("id_produit");
                        long id = !reader.IsDBNull(id_) ? reader.GetInt64(id_): 0L;
                        string nom = reader["nom"]?.ToString() ?? "";
                        int quantite_ = reader.GetOrdinal("quantite");
                        int quantite = !reader.IsDBNull(quantite_) ? reader.GetInt32(quantite_): 0;
                        string nom_fournisseur = reader["nom_fournisseur"]?.ToString() ?? "";

                        var produit = new Produit(id, nom, quantite, nom_fournisseur);
                        produits.Add(produit);
                    }
                    return produits;
                }
            }
        }

        public void DeleteById(long id){
        using(var conn = database.GetConnection())
            {
                string query = "DELETE FROM Produit where id_produit = @Id";

                using(NpgsqlCommand cmd = new NpgsqlCommand(query, conn))
                {
                    cmd.Parameters.AddWithValue("@Id", id);
                    cmd.ExecuteNonQuery();
                }
            }
        }
        public Produit UpdateProduct(Produit produit)
        {
            using(var conn = database.GetConnection())
            {
                string query = "UPDATE Produit Set nom = @nom, quantite = @quantite, nom_fournisseur = @nom_fournisseur WHERE id_produit = @id RETURNING id_produit";

                NpgsqlCommand cmd = new NpgsqlCommand(query, conn);
                cmd.Parameters.AddWithValue("@id", produit.Id);
                cmd.Parameters.AddWithValue("@nom", produit.Nom);
                cmd.Parameters.AddWithValue("@quantite", produit.Quantite);
                cmd.Parameters.AddWithValue("@nom_fournisseur", produit.Nom_fournisseur);
                var result = cmd.ExecuteScalar();

                long id = Convert.ToInt64(result);
                return new Produit(id, produit.Nom, produit.Quantite, produit.Nom_fournisseur);
            }
        }
    }
}