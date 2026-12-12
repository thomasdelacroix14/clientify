using Microsoft.AspNetCore.Mvc;
using clientify.src.model;
using clientify.src.service;


[ApiController]
[Route("api/[controller]")]
public class ClientController : ControllerBase{
    private readonly ClientService clientService = new ClientService();

    [HttpGet("get")]
    public ActionResult GetAllClients(){
        clientService.FindAll();
        return NoContent();
    }

    [HttpPost("create")]
    public ActionResult<Client> CreateClient(Client client){
        var new_client = clientService.CreateClient(client);
        return Ok(new_client);
    }

    [HttpDelete("{id}")]
    public ActionResult DeleteClientById(long id){
        clientService.DeleteById(id);
        return NoContent();
    }
}