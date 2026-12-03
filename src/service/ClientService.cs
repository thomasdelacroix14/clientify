using clientify.src.model;

namespace clientify.src.service
{
    public class ClientService{
        public Client Save(long id, string nom, string prenom, string numero, string email, string adresse, string ville, int code_postal)
        {
            return Client;
        }

        public void DeleteById(long id){return;}

        public Client UpdateClientNumero(string numero){return;}

        public Client UpdateClientAddress(string adresse){return;}

        public Client UpdateClientCity(string ville){return;}

        public Client UpdateClientCodePostal(int code_postal){return;}

        public Client UpdateClientEmail(string email){return;}

        public Client FindByLastname(){return;}

        public bool ExistsById(){return;}

        public Client FindAll(){return;}
    }
}