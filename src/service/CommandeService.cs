using clientify.src.model;
using Npgsql;

namespace clientify.src.service
{
    public class CommandeService{
        private readonly Database database = new Database();
        public void CreateCommand(Commande commande)
        {
            using(var conn = database.GetConnection)
            {
                string query = "";

                using(NpsqlCommand cmd = new NpsqlCommand(query, conn))
                {
                    cmd.Parameters.AddWithValue();
                    if (result == null || result == DBNull.Value)
                    {
                        return null;
                    }

                    long id = Convert.ToInt64(result)
;                    return new Commande();
                }
            }
        }
    }
}