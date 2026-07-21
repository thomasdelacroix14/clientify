namespace clientify.src.service
{
    public class ClientService{
        public Client Save(long id, string nom, string prenom, string numero, string email, string adresse, string ville, int code_postal)
        {
            var client = new Client();
            client.setId(id);
            client.setLastname(nom);
            client.setName(prenom);
            client.setNumero(numero);
            client.setEmail(email);
            client.setAddress(adresse);
            client.setCity(ville);
            client.setCodePostal(code_postal);
            return client;
        }

        public void DeleteById(long id){}

        public Client UpdateClientNumero(string numero){}

        public Client UpdateClientAddress(string adresse){}

        public Client UpdateClientCity(string ville){}

        public Client UpdateClientCodePostal(int code_postal){}

        public Client UpdateClientEmail(string email){}

        public Client FindByLastname(){}

        public bool ExistsById(){}

        public Client FindAll(){}
    }
}