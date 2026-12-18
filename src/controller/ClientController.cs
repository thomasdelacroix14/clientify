using Microsoft.AspNetCore.Mvc;
using clientify.src.model;
using clientify.src.service;


[ApiController]
[Route("api/[controller]")]
public class ClientController : ControllerBase{
    private readonly ClientService clientService = new ClientService();

    [HttpGet("get")]
    public ActionResult GetAllClients(){
        var clients = clientService.FindAll();
        if (clients == null)
        {
           return NoContent(); 
        }
        return Ok(clients);
    }

    [HttpPost("create")]
    public ActionResult<Client> CreateClient(Client client){
        var new_client = clientService.CreateClient(client);
        return Ok(new_client);
    }

    [HttpDelete("delete/{id}")]
    public ActionResult DeleteClientById(long id){
        clientService.DeleteById(id);
        return NoContent();
    }

    [HttpPut("update")]
    public ActionResult<Client> UpdateClient(Client client)
    {
        var update_client = clientService.UpdateClient(client);
        return Ok(update_client);
    }
}   