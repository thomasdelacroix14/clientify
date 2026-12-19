namespace clientify.src.model{
    public class Produit{
        public long Id{get; set;}
        public string Nom {get; set;}
        public int Quantite{get; set;}
        public string Nom_fournisseur{get; set;}

        public Produit(long id, string nom, int quantite, string nom_fournisseur){
            Id = id;
            Nom = nom;
            Quantite = quantite;
            Nom_fournisseur = nom_fournisseur;
        }
    }
}