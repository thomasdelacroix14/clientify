namespace clientify.src.model{
    public class Commande{
        public long Id{get; set;}
        public string Date{get; set;}

        public Commande(long id, string date){
            Id = id;
            Date = date;
        }
    }
}
