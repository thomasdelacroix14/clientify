using clientify.src.model;
using Npgsql;

namespace clientify.src.service
{
    public class ProduitService
    {
        private readonly Database database = new Database();

        public Produit CreateProduct(Produit produit){return null;}

        public List<Produit> FindAll(){return null;}

        public void DeleteById(long id){}

        public Client UpdateProduct(Produit produit){return null;}
    }
}