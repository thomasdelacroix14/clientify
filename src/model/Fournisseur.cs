namespace clientify.src.model{
    public class Fournisseur{
        public long Id{get; set;}
        public string Nom {get; set;}
        public string Numero{get; set;}
        public string Email{get; set;}
        public string Produit{get; set;}
        public string Quantite{get; set;}
        public string Prix{get; set;}

        public Fournisseur(long id, string nom, string numero, string email, string produit, string quantite, string prix){
            Id = id;
            Nom = nom;
            Numero = numero;
            Email = email;
            Produit = produit;
            Quantite = quantite;
            Prix = prix;
        }
    }
}