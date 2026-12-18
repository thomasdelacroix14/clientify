namespace clientify.src.model{
    public class Commande{
        public long Id{get; set;}
        public string Numero{get; set;}
        public string Produit{get; set;}
        public string Quantite{get; set;}
        public string TVA{get; set;}
        public string Prix{get; set;}
        public string Nom{get; set;}
        public string Adresse{get; set;}
        public string Ville{get; set;}
        public string Code_postal{get; set;}
        public string Date{get; set;}

        public Commande(long id, string numero, string produit, string quantite, string tva, string prix, string nom, string adresse, string ville, string code_postal, string date){
            Id = id;
            Numero = numero;
            Produit = produit;
            Quantite = quantite;
            TVA = tva;
            Prix = prix;
            Nom = nom;
            Adresse = adresse;
            Ville = ville;
            Code_postal = code_postal;
            Date = date;
        }
    }
}
