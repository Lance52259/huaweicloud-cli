# KVS (KVS) Error Codes

This file is the model error code table for all operations of the service KVS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| KVS.00001001 |  | Invalid request parameter | Make modifications based on the error messages returned |
| KVS.00001002 |  | Requested store not found, or the store status was incorrect | Try another store name |
| KVS.00001003 |  | Requested table not found, or the table status was incorrect | Try another table name |
| KVS.00001004 |  | The request size too large | Reduce the request size |
| KVS.00001005 |  | The request body received was incomplete due to network exceptions or other errors | Try again |
| KVS.00001006 |  | Invalid request | The request body was invalid or not passed Make modifications based on the error messages returned |
| KVS.00001007 |  | Stores too many | Delete some stores and try again |
| KVS.00001008 |  | Tables too many | The request body was invalid or not passed Make modifications based on the error messages returned |
| KVS.00001009 |  | Key-value pairs too many in a single partition |  |
| KVS.000010010 |  | Access denied The request did not contain a date header or the header format was wrong | Provide a correct date header in the request |
| KVS.00001011 |  | Insufficient permissions | Check the permissions |
| KVS.00001012 |  | Your account is in arrears or your account balance insufficient | Top up your account or pay your past due balance |
| KVS.00001013 |  | Insufficient storage | Increase quota or delete some objects |
| KVS.00001014 |  | The specified store was not found | Create a store and try again |
| KVS.00001015 |  | The specified table was not found | Create a table and try again |
| KVS.00001016 |  | The specified key was not found | Create a key-value pair |
| KVS.00001017 |  | Reads and writes on the socket timed out | Check the network and try again, or contact technical support |
| KVS.00001018 |  | The requested store already exists | Try another store name |
| KVS.00001019 |  | The store you tried to delete is not empty | Empty the store and then delete it |
| KVS.00001020 |  | The requested table already exists | Try another table name |
| KVS.00001021 |  | The table you tried to delete is not empty | Empty the table and then delete it |
| KVS.00001022 |  | A conflicting operation is being performed on this resource | Try again later |
| KVS.00001023 |  | Too many requests | Reduce your request frequency |
| KVS.00000001 |  | Internal error Try again later | Contact technical support |
| KVS.00000002 |  | Request method not allowed by the server | Contact technical support |
| KVS.00000003 |  | Too many requests | Reduce your request frequency |
| KVS.00005000 |  | Store creation not allowed in this region. | Try again later |
| KVS.00005001 |  | Regions too many | Reduce your regions |
| KVS.00005002 |  | PITR has been enabled for a table | Do not enable PITR repeatedly |
| KVS.00005004 |  | The backup name already exists | Try another backup name |
| KVS.00005006 |  | The backup name already exists |  |
| KVS.00005007 |  | The backup is being created | Wait until the backup creation is complete |
| KVS.00005008 |  | Invalid backup name | Try another backup name |
| KVS.00005009 |  | Invalid recovery point in time | Change another recovery point in time |
| KVS.00005010 |  | Local secondary indexes too many | Reduce local secondary indexes |
| KVS.00005011 |  | Global secondary indexes too many | Reduce global secondary indexes |
| KVS.00005012 |  | Invalid definition of index schema for primary key | Check the definition parameters of schema |
| KVS.00005013 |  | Invalid definition of local secondary index schema | Check the definition parameters of schema |
| KVS.00005014 |  | Invalid definition of global secondary index schema | Check the definition parameters of schema |
| KVS.00005015 |  | Invalid definition of index schema for primary key | Do not enable PITR repeatedly |
| KVS.00005016 |  | Condition expressions too many, the syntax incorrect, or the predefined variable not found | Check the definition of condition expressions |
| KVS.00005017 |  | Condition expression was a false proposition |  |
| KVS.00005018 |  | The key-value size too large | Reduce the key-value size |
| KVS.00005019 |  | Invalid offset value specified by ReturnPartialBlob | Modify the offset value |
| KVS.00005020 |  | Batch operations too large in size or too many in number | Reduce the number of batch operations |

