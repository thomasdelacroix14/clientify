using Microsoft.AspNetCore.Mvc;
using clientify.src.model;
using clientify.src.service;


public class ClientController{
    private readonly ClientService clientService = new ClientService();
    public IEnumerable<Client> GetAllClients(){
        return clientService.FindAll();
    }

    public Client GetClientByLastname(){return;}

    public Client CreateClient(){
        return clientService.Save();
    }

    public void DeleteClientById(long id){
        return clientService.Delete(client);
    }
}