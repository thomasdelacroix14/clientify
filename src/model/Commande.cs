namespace clientify.src.model{
    public class Commande{
        public long Id{get; set;}
        public int Numero{get; set;}
        public string Produit{get; set;}
        public int Quantite{get; set;}
        public string TVA{get; set;}
        public string Prix{get; set;}
        public string Nom{get; set;}
        public string Adresse{get; set;}
        public string Date{get; set;}

        public Commande(long id, int numero, string produit, int quantite, string tva, string prix, string nom, string adresse, string date){
            Id = id;
            Numero = numero;
            Produit = produit;
            Quantite = quantite;
            TVA = tva;
            Prix = prix;
            Nom = nom;
            Adresse = adresse;
            Date = date;
        }
    }
}
