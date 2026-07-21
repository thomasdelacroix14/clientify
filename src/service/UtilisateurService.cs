namespace clientify.src.service
{
    public class UtilisateurService
    {
        public Utilisateur Save(long id, string email, string password)
        {
            var user = new Utilisateur();
            user.setId(id);
            user.setEmail(email);
            user.setPassword(password);
            return user;
        }

        public void DeleteById(long id){}
    }
}