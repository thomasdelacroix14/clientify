namespace clientify.src.model
{
    public class Utilisateur
    {
        public long Id{get; set;}
        public string Email{get; set;}
        public string Password{get; set;}

        public Utilisateur(long id, string email, string password)
        {
            Id = id;
            Email = email;
            Password = password;
        }
    }
}