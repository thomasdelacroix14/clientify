using Microsoft.AspNetCore.Mvc;
using clientify.src.model;
using clientify.src.service;


public class CommandeController{
    private readonly CommandeService commandeService = new CommandeService();
    public List<Commande> getAllCommands(){return;}

    public void CreateCommand(){
        var commande = new Commande();
        commandeService.Save(commande);
    }
}