# ListInstances

This API is used to query DB instances and their details.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --charge_mode
    optional    string    query    Billing mode. **postPaid**: pay-per-use billing. **prePaid**: yearly/monthly billing.
  --datastore_type
    optional    string    query    Database type. Its value is case-sensitive.
    
    GaussDB
  --id
    optional    string    query    Instance ID.
    
    The asterisk (*) is reserved for the system. If the instance ID starts with *, it indicates that fuzzy match is performed based on the value following *. Otherwise, the exact match is performed based on the instance ID. The value cannot contain only asterisks (*).
  --limit
    optional    integer    query    Number of records to be queried. The default value is **100**. The value must be a positive integer. The minimum value is **1** and the maximum value is **100**.
  --name
    optional    string    query    Instance name.
    
    The asterisk (*) is reserved for the system. If the instance name starts with *, it indicates that fuzzy match is performed based on the value following *. Otherwise, the exact match is performed based on the instance name. The value cannot contain only asterisks (*).
  --offset
    optional    integer    query    Index offset. If **offset** is set to N, the resource query starts from the N+1 piece of data. The default value is **0**, indicating that the query starts from the first piece of data. The value must be a positive integer.
  --subnet_id
    optional    string    query    Network ID of the subnet.Method 1: Log in to VPC console and click the target subnet on the **Subnets** tab page. You can view the network ID on the displayed page.Method 2: Call the API used to query subnets. For details, see [Querying Subnets] (https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_subnet01_0003.html).
  --tags
    optional    array<string>    query    Queries based on the instance tag keys and values.{key} indicates the tag key. It must be unique and cannot be empty. It can contain up to 127 Unicode characters. **key** cannot be an empty string, a space, or left blank. Before using **key**, delete single-byte character (SBC) spaces before and after the value. The value cannot contain the following special characters: +/?#&=,%{value} indicates the tag value, which can be empty. It can contain up to 255 Unicode characters. Before using **value**, delete SBC spaces before and after the value. The value cannot contain the following special characters: +/?#&=,%If the value is empty, it indicates **any_value** (querying any value).To query instances with multiple tag keys and values, separate key-value pairs with commas (,). A maximum of 10 key-value pairs are supported.
  --type
    optional    string    query    DB instance type to be queried. Currently, the value can only be **Enterprise** (case sensitive), indicating a distributed instance. Currently, the value can only be **Ha** (case sensitive), indicating a primary/standby instance.
  --vpc_id
    optional    string    query    VPC ID.Method 1: Log in to the VPC console and view the VPC ID in the VPC details.Method 2: Call the API used to query VPCs. For details, see [Querying VPCs] (https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_api01_0003.html).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "charge_mode": "value",
    "datastore_type": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "subnet_id": "value",
    "tags": [
      "value1"
    ],
    "type": "value",
    "vpc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instances.[N].id
    string    Instance ID.
  instances.[N].name
    string    Instance name.
  instances.[N].status
    string    Instance status.
    
    Valid value:
    
    **BUILD**: The instance is being created.
    
    **ACTIVE**: The instance is normal.
    
    **FAILED**: The instance is abnormal.
    
    **FROZEN**: The instance is frozen.
    
    **EXPANDING**: CNs or DNs are being added to the instance.
    
    **REBOOTING**: The instance is being rebooted.
    
    **UPGRADING**: The instance is being upgraded.
    
    **RESTORING**: The instance is being restored.
    
    **BACKING UP**: The instance is being backed up.
    
    **REDUCING REPLICATION**: The number of replicas is being reduced.
    
    **STORAGE FULL**: The instance storage is full.
  instances.[N].private_ips.[N]
    array<string>    Private IP addresses. It is a blank string until ECSs where the CNs of distributed instances are located are created. It is a blank string until ECSs where the DNs of primary/standby instances are located are created.
  instances.[N].public_ips.[N]
    array<string>    EIPs. This parameter cannot be left blank after an EIP is bound.
  instances.[N].port
    integer    Database port number. The GaussDB database port ranges from 1024 to 39998 (excluding the following which are occupied by the system and cannot be used: 2378, 2379, 2380, 4999, 5000, 5999, 6000, 6001, 8097, 8098, 20049, 20050, 21731, and 21732).The default value is **8000**.
  instances.[N].type
    string    Instance type. The value is **enterprise**, indicating a distributed instance (enterprise edition). The value is **Ha**, indicating a primary/standby instance.
  instances.[N].ha.consistency
    string    Database consistency type. This parameter is available only for distributed instances. The value can be **strong** or **eventual**, indicating strong consistency and eventual consistency, respectively.
  instances.[N].ha.replication_mode
    string    Replication mode for the standby node. The value cannot be empty. Value: **sync**
    Note:
    **sync** indicates synchronous replication.
  instances.[N].replica_num
    integer    Number of replicas.
  instances.[N].region
    string    Region where the instance is deployed.
  instances.[N].datastore.type
    string    DB engine.
  instances.[N].datastore.version
    string    DB engine version.
  instances.[N].datastore.complete_version
    string    -
  instances.[N].datastore.hotfix_versions
    string    -
  instances.[N].datastore.target_version
    string    Target version that the database is being upgraded to.
  instances.[N].datastore.hotfix_finished_times.[N]
    array<string>    List of time when the hot patch installation is complete.
    
    The time when the hot patch installation is complete is expressed in the "yyyy-mm-dd hh:mm:ss timezone" format.
    
    timezone indicates the time zone.
  instances.[N].created
    string    Creation time in the "yyyy-mm-dd hh:mm:ss timezone" format.
    
    **timezone** indicates the time zone.
    
    Note: When the instance is being created, the value is the time when the creation request is delivered. After the instance is created, the value is the time when the creation is complete.
  instances.[N].updated
    string    Update time. The format is the same as that of the **created** field.
    
    The value is empty unless the DB instance creation is complete.
  instances.[N].db_user_name
    string    Default username.
  instances.[N].vpc_id
    string    VPC ID.
  instances.[N].subnet_id
    string    Network ID of the subnet.
  instances.[N].security_group_id
    string    Security group ID.
  instances.[N].flavor_ref
    string    Specification code.
  instances.[N].flavor_info.vcpu
    integer    Number of vCPUs.
  instances.[N].flavor_info.mem
    integer    Memory size.
  instances.[N].volume.type
    string    Disk type.
  instances.[N].volume.size
    integer    Disk size.
  instances.[N].switch_strategy
    string    Database switchover policy. The value can be **reliability** or **availability**, indicating the reliability first and availability first, respectively.
    If no switchover policy is selected during the creation, the switchover policy is not displayed.
  instances.[N].backup_strategy.start_time
    string    Backup time window. The creation of an automated backup will be triggered during the backup time window.
    
    The time is in the UTC format.
  instances.[N].backup_strategy.keep_days
    integer    Backup retention days.
    
    Value range: **1**-**732**
  instances.[N].maintenance_window
    string    Maintenance window in the UTC format.
  instances.[N].nodes.[N].id
    string    Node ID.
  instances.[N].nodes.[N].name
    string    Node name.
  instances.[N].nodes.[N].role
    string    Node type. The value can be **master** or **slave**, indicating the primary node and standby node respectively.
  instances.[N].nodes.[N].status
    string    Node status.
  instances.[N].nodes.[N].availability_zone
    string    AZ.
  instances.[N].nodes.[N].private_ip
    string    Private IP address of a node. For distributed instances, this parameter is suitable only for CNs. For primary/standby instances, this parameter is suitable for all nodes. This parameter is displayed after an ECS is created.
  instances.[N].nodes.[N].public_ip
    string    EIP that has been bound. For distributed instances, this parameter is suitable only for CNs. For primary/standby instances, this parameter is suitable for all nodes. This parameter is displayed after an ECS is created and bound to an EIP.
  instances.[N].enterprise_project_id
    string    Enterprise project ID. If an instance does not belong to any enterprise project, the default value is **0**.
  instances.[N].instance_mode
    string    **basic** indicates the basic edition and **enterprise** indicates the enterprise edition.
  instances.[N].disk_encryption_id
    string    Disk encryption key ID. This parameter is displayed only when the instance with disk encryption enabled.
  instances.[N].charge_info.charge_mode
    string    Billing mode.
    
    Valid value:
    
    **postPaid**: pay-per-use billing.
    
    **prePaid**: yearly/monthly billing.
  instances.[N].time_zone
    string    Time zone.
  instances.[N].tags.[N].key
    string    Tag key.
  instances.[N].tags.[N].value
    string    Tag value.
  instances.[N].backup_used_space
    string    Used backup space, in KB.
  total_count
    integer    Total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n    \"instances\": [\n        {\n            \"id\": \"b331ed66cc3249f78bc20737308c01f4in14\",\n            \"status\": \"ACTIVE\",\n            \"name\": \"gauss-9e88\",\n            \"port\": 8000,\n            \"type\": \"enterprise\",\n            \"ha\": {\n                \"consistency\": \"strong\",\n                \"replication_mode\": \"sync\"\n            },\n            \"region\": \"cn-xianhz-1\",\n            \"datastore\": {\n                \"type\": \"GaussDB(for openGauss)\",\n                \"version\": \"2.7\"\n                \"complete_version\": '2.7.2'\n                \"hotfix_versions\": '2.7.2.1, 2.7.2.2'\n            },\n            \"created\": \"2021-01-15 01:46:40 UTC\",\n            \"updated\": \"2021-01-15 02:05:03 UTC\",\n            \"volume\": {\n                \"type\": \"ULTRAHIGH\",\n                \"size\": 120\n            },\n            \"nodes\": [\n                {\n                    \"id\": \"02ebf757aaf94074855f49cc6e0e4712no14\",\n                    \"name\": \"gauss-9e88_gaussdbv5cn_2\",\n                    \"role\": \"master\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"0a87b8ecbfeb46aba1409cfc0f0d5c34no14\",\n                    \"name\": \"gauss-9e88_gaussdbv5cn_0\",\n                    \"role\": \"master\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"2d9fec1ab3834936b074d63acf48b1f2no14\",\n                    \"name\": \"gauss-9e88_gaussdbv5dn3_2\",\n                    \"role\": \"master\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"48bb08a2d635435891ac0caa1c0bf2e3no14\",\n                    \"name\": \"gauss-9e88_gaussdbv5dn1_0\",\n                    \"role\": \"master\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"5df830f652204827ada32f8bc28b107eno14\",\n                    \"name\": \"gauss-9e88_gaussdbv5dn1_1\",\n                    \"role\": \"slave\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"8a97a246cee841b38c5b47290d4c9c38no14\",\n                    \"name\": \"gauss-9e88_gaussdbv5cn_1\",\n                    \"role\": \"master\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"8c1a3f8eecca4d9e9974a868bb6dd942no14\",\n                    \"name\": \"gauss-9e88_gaussdbv5dn2_0\",\n                    \"role\": \"master\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"9bd0c80b8a684cc9bd7d99dd5adffb07no14\",\n                    \"name\": \"gauss-9e88_gaussdbv5dn3_1\",\n                    \"role\": \"slave\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"9e2a3cd541e249d4af5aa57c5d3a7f39no14\",\n                    \"name\": \"gauss-9e88_gaussdbv5dn1_2\",\n                    \"role\": \"slave\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"b046d28989ec4ae5a1a9ab20fe65f248no14\",\n                    \"name\": \"gauss-9e88_gaussdbv5dn2_2\",\n                    \"role\": \"slave\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"b614cc12fd3742dbb230245f88a7bf00no14\",\n                    \"name\": \"gauss-9e88_gaussdbv5dn3_0\",\n                    \"role\": \"slave\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"caba8e88c3c84ae58202f1f589490611no14\",\n                    \"name\": \"gauss-9e88_gaussdbv5dn2_1\",\n                    \"role\": \"slave\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                }\n            ],\n            \"private_ips\": [\n                \"192.168.28.81 / 192.168.27.52 / 192.168.16.253\"\n            ],\n            \"public_ips\": [],\n            \"replice_num\": 3,\n            \"db_user_name\": \"root\",\n            \"vpc_id\": \"5f84a5c4-2f93-41de-8359-d7acedb585cc\",\n            \"subnet_id\": \"300036af-a92f-4e9e-8e9f-7d20e7878b05\",\n            \"security_group_id\": \"2dcfd40a-8f32-46b8-8a47-6cfab5eba163\",\n            \"flavor_ref\": \"gaussdb.opengauss.ee.dn.m6.large.8.in\",\n            \"flavor_info\": {\n                \"vcpu\": 2,\n                \"mem\": 16\n            },\n            \"switch_strategy\": \"Reliability\",\n            \"charge_info\": {\n                \"charge_mode\": \"prePaid\"\n            },\n            \"backup_strategy\": {\n                \"start_time\": \"19:00-20:00\",\n                \"keep_days\": 7\n            },\n            \"maintenance_window\": \"18:00-22:00\",\n            \"disk_encryption_id\": \"24ae42b5-4009-4ea2-b66a-0b211e424dab\",\n            \"enterprise_project_id\": \"6e76681b-a2f5-4c5f-97c5-ba4fd3c0dfb2\",\n            \"instance_mode\": \"enterprise\",\n            \"time_zone\": \"UTC+08:00\",\n            \"order_id\": \"CS2101150917EUW8N\",\n            \"backup_used_space\": \"37846\"\n        },\n        {\n            \"id\": \"226b4afcfcc84c86bf1b9cb345d3b00fin14\",\n            \"status\": \"ACTIVE\",\n            \"name\": \"UTS-gauss-ad53-2C3D\",\n            \"port\": 8000,\n            \"type\": \"enterprise\",\n            \"ha\": {\n                \"consistency\": \"strong\",\n                \"replication_mode\": \"sync\"\n            },\n            \"region\": \"cn-xianhz-1\",\n            \"datastore\": {\n                \"type\": \"GaussDB(for openGauss)\",\n                \"version\": \"2.7\"\n                \"complete_version\": '2.7.2'\n                \"hotfix_versions\": '2.7.2.1, 2.7.2.2'\n            },\n            \"created\": \"2021-01-08 09:18:27 UTC\",\n            \"updated\": \"2021-01-14 13:25:03 UTC\",\n            \"volume\": {\n                \"type\": \"ULTRAHIGH\",\n                \"size\": 120\n            },\n            \"nodes\": [\n                {\n                    \"id\": \"07538a1def584cee99e2a5685eeab36ano14\",\n                    \"name\": \"UTS-gauss-ad53-2C3D_gaussdbv5dn3_1\",\n                    \"role\": \"slave\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"21f41baba1e2454f82331b7cb5aeabe5no14\",\n                    \"name\": \"UTS-gauss-ad53-2C3D_gaussdbv5dn1_2\",\n                    \"role\": \"master\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"2909771a3b3e4e3998f9388e77d22391no14\",\n                    \"name\": \"UTS-gauss-ad53-2C3D_gaussdbv5dn1_0\",\n                    \"role\": \"slave\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"2bd9a90a5da242a6b0743a7f597f6106no14\",\n                    \"name\": \"UTS-gauss-ad53-2C3D_gaussdbv5dn2_2\",\n                    \"role\": \"master\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"77092f1dadb74d3ea13d28269cdd3590no14\",\n                    \"name\": \"UTS-gauss-ad53-2C3D_gaussdbv5dn3_2\",\n                    \"role\": \"master\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"a46bfaa6d5a24355a60fce7432b964cano14\",\n                    \"name\": \"UTS-gauss-ad53-2C3D_gaussdbv5dn3_0\",\n                    \"role\": \"slave\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"aa5277736f3844e2a7adeb9de529e2b1no14\",\n                    \"name\": \"UTS-gauss-ad53-2C3D_gaussdbv5dn2_1\",\n                    \"role\": \"slave\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"b1d798e4ea7344dfa95032984bc6cfd7no14\",\n                    \"name\": \"UTS-gauss-ad53-2C3D_gaussdbv5cn_1\",\n                    \"role\": \"master\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"b9a46540186f4c0781eabaa2a79594cbno14\",\n                    \"name\": \"UTS-gauss-ad53-2C3D_gaussdbv5dn1_1\",\n                    \"role\": \"slave\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"d283813030364060ab64371d50294977no14\",\n                    \"name\": \"UTS-gauss-ad53-2C3D_gaussdbv5dn2_0\",\n                    \"role\": \"slave\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"eb7bce29b2284cd290405eaddc1b1a1eno14\",\n                    \"name\": \"UTS-gauss-ad53-2C3D_gaussdbv5cn_0\",\n                    \"role\": \"master\",\n                    \"status\": \"FAILED\",\n                    \"availability_zone\": \"az2xahz\"\n                }\n            ],\n            \"private_ips\": [\n                \"192.168.30.44 / 192.168.29.231\"\n            ],\n            \"public_ips\": [\n                \"10.154.217.248\"\n            ],\n            \"db_user_name\": \"root\",\n            \"vpc_id\": \"5f84a5c4-2f93-41de-8359-d7acedb585cc\",\n            \"subnet_id\": \"300036af-a92f-4e9e-8e9f-7d20e7878b05\",\n            \"security_group_id\": \"2dcfd40a-8f32-46b8-8a47-6cfab5eba163\",\n            \"flavor_ref\": \"gaussdb.opengauss.ee.dn.m6.large.8.in\",\n            \"flavor_info\": {\n                \"vcpu\": 2,\n                \"mem\": 16\n            },\n            \"switch_strategy\": \"Reliability\",\n            \"charge_info\": {\n                \"charge_mode\": \"prePaid\"\n            },\n            \"backup_strategy\": {\n                \"start_time\": \"18:00-19:00\",\n                \"keep_days\": 7\n            },\n            \"maintenance_window\": \"18:00-22:00\",\n            \"enterprise_project_id\": \"0\",\n            \"instance_mode\": \"enterprise\",\n            \"time_zone\": \"UTC+08:00\",\n            \"order_id\": \"CS21010817315KY81\",\n            \"backup_used_space\": \"55824\"\n        },\n        {\n            \"id\": \"706c65c3dd7d497ab16f5b3a113690abin14\",\n            \"status\": \"ACTIVE\",\n            \"name\": \"UTS-gauss-7362\",\n            \"port\": 8000,\n            \"type\": \"enterprise\",\n            \"ha\": {\n                \"replication_mode\": \"sync\"\n            },\n            \"region\": \"cn-xianhz-1\",\n            \"datastore\": {\n                \"type\": \"GaussDB(for openGauss)\",\n                \"version\": \"2.7\"\n                \"complete_version\": '2.7.2'\n                \"hotfix_versions\": '2.7.2.1, 2.7.2.2'\n            },\n            \"created\": \"2020-12-23 03:21:41 UTC\",\n            \"updated\": \"2021-01-15 02:32:13 UTC\",\n            \"volume\": {\n                \"type\": \"ULTRAHIGH\",\n                \"size\": 80\n            },\n            \"nodes\": [\n                {\n                    \"id\": \"25b7f16ee4084b7884d52f1bdfab4e68no14\",\n                    \"name\": \"UTS-gauss-7362_gaussdbv5dn1_2\",\n                    \"role\": \"master\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"ad6f02f31744422fa8ce487e81c9e7afno14\",\n                    \"name\": \"UTS-gauss-7362_gaussdbv5cn_0\",\n                    \"role\": \"master\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"b30c56582bf44a548e3bb5b5af6c4773no14\",\n                    \"name\": \"UTS-gauss-7362_gaussdbv5dn1_1\",\n                    \"role\": \"slave\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                },\n                {\n                    \"id\": \"f79ea0600cba42b2888bd9bd67e52a79no14\",\n                    \"name\": \"UTS-gauss-7362_gaussdbv5dn1_0\",\n                    \"role\": \"slave\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az2xahz\"\n                }\n            ],\n            \"private_ips\": [\n                \"192.168.26.70\"\n            ],\n            \"public_ips\": [],\n            \"replice_num\": 3,\n            \"db_user_name\": \"root\",\n            \"vpc_id\": \"5f84a5c4-2f93-41de-8359-d7acedb585cc\",\n            \"subnet_id\": \"300036af-a92f-4e9e-8e9f-7d20e7878b05\",\n            \"security_group_id\": \"2dcfd40a-8f32-46b8-8a47-6cfab5eba163\",\n            \"flavor_ref\": \"gaussdb.opengauss.ee.dn.m6.large.8.in\",\n            \"flavor_info\": {\n                \"vcpu\": 2,\n                \"mem\": 16\n            },\n            \"switch_strategy\": \"Reliability\",\n            \"charge_info\": {\n                \"charge_mode\": \"postPaid\"\n            },\n            \"backup_strategy\": {\n                \"start_time\": \"16:00-17:00\",\n                \"keep_days\": 7\n            },\n            \"maintenance_window\": \"18:00-22:00\",\n            \"enterprise_project_id\": \"0\",\n            \"instance_mode\": \"enterprise\",\n            \"time_zone\": \"UTC+08:00\",\n            \"backup_used_space\": \"2808436\"\n        },\n        {\n            \"id\": \"4ad42d079a3948d88c28d6236211b21ein14\",\n            \"status\": \"ACTIVE\",\n            \"name\": \"UTS-gauss-4336\",\n            \"port\": 8000,\n            \"type\": \"enterprise\",\n            \"ha\": {\n                \"replication_mode\": \"sync\"\n            },\n            \"region\": \"cn-xianhz-1\",\n            \"datastore\": {\n                \"type\": \"GaussDB(for openGauss)\",\n                \"version\": \"2.7\"\n                \"complete_version\": '2.7.2'\n                \"hotfix_versions\": '2.7.2.1, 2.7.2.2'\n            },\n            \"created\": \"2020-12-03 14:28:53 UTC\",\n            \"updated\": \"2021-01-14 13:20:10 UTC\",\n            \"volume\": {\n                \"type\": \"ULTRAHIGH\",\n                \"size\": 40\n            },\n            \"nodes\": [\n                {\n                    \"id\": \"254dbda6f03643519ad64b39481bd11cno14\",\n                    \"name\": \"UTS-gauss-4336_gaussdbv5dn1_2\",\n                    \"role\": \"master\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az1xahz\"\n                },\n                {\n                    \"id\": \"6ad76d4db26443c2a93b280739a31558no14\",\n                    \"name\": \"UTS-gauss-4336_gaussdbv5dn1_1\",\n                    \"role\": \"slave\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az1xahz\"\n                },\n                {\n                    \"id\": \"9fdebf821bdf444a8689b19c0ff588ceno14\",\n                    \"name\": \"UTS-gauss-4336_gaussdbv5cn_0\",\n                    \"role\": \"master\",\n                    \"status\": \"FAILED\",\n                    \"availability_zone\": \"az1xahz\"\n                },\n                {\n                    \"id\": \"dd64bdbc02a542d88823b1582f772d25no14\",\n                    \"name\": \"UTS-gauss-4336_gaussdbv5cn_1\",\n                    \"role\": \"master\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az1xahz\"\n                },\n                {\n                    \"id\": \"de3c41461045466faf6c2b96eb709540no14\",\n                    \"name\": \"UTS-gauss-4336_gaussdbv5dn1_0\",\n                    \"role\": \"slave\",\n                    \"status\": \"ACTIVE\",\n                    \"availability_zone\": \"az1xahz\"\n                }\n            ],\n            \"private_ips\": [\n                \"192.168.30.93 / 192.168.29.232\"\n            ],\n            \"public_ips\": [],\n            \"db_user_name\": \"root\",\n            \"vpc_id\": \"5f84a5c4-2f93-41de-8359-d7acedb585cc\",\n            \"subnet_id\": \"300036af-a92f-4e9e-8e9f-7d20e7878b05\",\n            \"security_group_id\": \"2dcfd40a-8f32-46b8-8a47-6cfab5eba163\",\n            \"flavor_ref\": \"gaussdb.opengauss.ee.dn.m6.large.8.in\",\n            \"flavor_info\": {\n                \"vcpu\": 2,\n                \"mem\": 16\n            },\n            \"switch_strategy\": \"Reliability\",\n            \"charge_info\": {\n                \"charge_mode\": \"postPaid\"\n            },\n            \"backup_strategy\": {\n                \"start_time\": \"18:00-19:00\",\n                \"keep_days\": 7\n            },\n            \"maintenance_window\": \"18:00-22:00\",\n            \"enterprise_project_id\": \"0\",\n            \"instance_mode\": \"basic\",\n            \"time_zone\": \"UTC+08:00\",\n            \"backup_used_space\": \"4337430\"\n        }\n    ],\n    \"total_count\": 4"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
