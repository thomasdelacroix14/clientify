public class CommandeController{
    private readonly CommandService commandetService = new CommandeService();
    public List<Command> getAllCommands(){}

    public void CreateCommand(){
        var commande = new Commande();
        commandeService.Save(commande);
    }
}