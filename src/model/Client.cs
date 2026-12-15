namespace clientify.src.model{
    public class Client{
        public long Id{get; set;}
        public string Nom {get; set;}
        public string Prenom{get; set;}
        public string Numero{get; set;}
        public string Email{get; set;}
        public string Adresse{get; set;}
        public string Ville{get; set;}
        public string Code_postal{get; set;}

        public Client(long id, string nom, string prenom, string numero, string email, string adresse, string ville, string code_postal){
            Id = id;
            Nom = nom;
            Prenom = prenom;
            Numero = numero;
            Email = email;
            Adresse = adresse;
            Ville = ville;
            Code_postal = code_postal;
        }
    }
}

