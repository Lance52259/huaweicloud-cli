# ListDatabaseInstances

This API is used to query DB instances and their details.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3.3/{{project_id}}/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --charge_mode
    optional    string    query    **Definition**:
    Billing mode.
    **Constraints**:
    N/A
    **Range**:
    postPaid: pay-per-use billing.  prePaid: yearly/monthly billing.
    **Default Value**:
    N/A
  --datastore_type
    optional    string    query    **Definition**:
    Database type. Its value is case-sensitive and can be GaussDB.
    **Constraints**:
    N/A
    **Range**:
    GaussDB: GaussDB database.
    **Default Value**:
    GaussDB
  --id
    optional    string    query    **Definition**:
    Instance ID.  The asterisk (\) is reserved for the system. If the instance ID starts with \, fuzzy match is performed based on the value following \. Otherwise, the exact match is performed based on the instance ID. The value cannot only contain asterisks (\).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --limit
    optional    integer    query    **Definition**:
    Number of records returned by a query.
    **Constraints**:
    N/A
    **Range**:
    1–100
    **Default Value**:
    100
  --name
    optional    string    query    **Definition**:
    DR task name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --offset
    optional    integer    query    **Definition**:
    Index offset. If offset is set to N, the query starts from the N + 1 piece of data. If action is set to filter, offset is 0 by default, indicating that the query starts from the first piece of data. Unit: records.
    **Constraints**:
    N/A
    **Range**:
    0–2147483647
    **Default Value**:
    0
  --subnet_id
    optional    string    query    **Definition**:
    Network ID of the subnet.    Method 1: Log in to the VPC console and click the target subnet on the Subnets page. You can view the network ID on the displayed page.  Method 2: Query the VPC ID through the VPC API. For details, see [Querying Subnets](https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_subnet01_0003.html).  Method 2: See "Querying Subnets" in Virtual Private Cloud API Reference.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --tags
    optional    array<string>    query    **Definition**:
    Tag key-value pairs of the instance.    {key} indicates the tag key. It must be unique and cannot be empty. Each tag key can contain a maximum of 127 Unicode characters. key cannot be an empty string, a space, or left blank. Before using key, delete single-byte character (SBC) spaces before and after it. The value cannot contain the following special characters: +/?#&=,%  {value} indicates the tag value, which can be empty. Each tag value can contain a maximum of 255 Unicode characters. Before using value, delete SBC spaces before and after it. The value cannot contain the following special characters: +/?#&=,%   If the tag value is left blank, it indicates any_value (querying any value).  To query instances with multiple tag key-value pairs, separate the pairs with commas (,). A maximum of 10 key-value pairs are supported.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --type
    optional    string    query    **Definition**:
    Instance type. The value is case-sensitive.
    **Constraints**:
    N/A
    **Range**:
    Enterprise (case-sensitive): distributed instances (in the independent deployment)  Centralization_standard (case-sensitive): centralized instances.
    **Default Value**:
    N/A
  --vpc_id
    optional    string    query    **Definition**:
    VPC ID.    Method 1: Log in to the VPC console and query the VPC ID in the VPC details page.  Method 2: Query the VPC ID through the VPC API. For details, see [Querying VPCs](https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_api01_0003.html).  Method 2: See "Querying VPCs" in Virtual Private Cloud API Reference.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListDatabaseInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListDatabaseInstances --skeleton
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
hcloud GaussDBforopenGauss ListDatabaseInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instances.[N].id
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].name
    string    **Definition**:
    DR task name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].status
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].private_ips.[N]
    array<string>    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].public_ips.[N]
    array<string>    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].port
    integer    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].type
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].ha.consistency
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].ha.replication_mode
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].replica_num
    integer    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].region
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].datastore.type
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].datastore.version
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].datastore.complete_version
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].datastore.target_version
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].datastore.complete_kernel_version
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].datastore.hotfix_version_infos.[N].version
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].datastore.hotfix_version_infos.[N].upgrade_finished_time
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].created
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].updated
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].db_user_name
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].vpc_id
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].subnet_id
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].security_group_id
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].flavor_ref
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].flavor_info.vcpu
    integer    Number of vCPUs.
  instances.[N].flavor_info.mem
    integer    Memory size.
  instances.[N].volume.type
    string    Disk type.
  instances.[N].volume.size
    integer    Disk size.
  instances.[N].switch_strategy
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].backup_strategy.start_time
    string    Backup time window. The creation of an automated backup will be triggered during the backup time window.
    
    The time is in the UTC format.
  instances.[N].backup_strategy.keep_days
    integer    Backup retention days.
    
    Value range: **1**-**732**
  instances.[N].maintenance_window
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].nodes.[N].id
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].nodes.[N].name
    string    **Definition**:
    DR task name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].nodes.[N].role
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].nodes.[N].status
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].nodes.[N].availability_zone
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].nodes.[N].private_ip
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].nodes.[N].public_ip
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].nodes.[N].component_names
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].enterprise_project_id
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].instance_mode
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].disk_encryption_id
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].charge_info.charge_mode
    string    Billing mode.
    
    Valid value:
    
    **postPaid**: pay-per-use billing.
    
    **prePaid**: yearly/monthly billing.
  instances.[N].time_zone
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].tags.[N].key
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].tags.[N].value
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].disk_usage
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].mysql_compatibility.port
    string    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  total_count
    integer    **Definition**:
    Total number of instances.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "backup_strategy": {
        "keep_days": 7,
        "start_time": "19:00-20:00"
      },
      "charge_info": {
        "charge_mode": "prePaid"
      },
      "created": "2021-01-15 01:46:40 UTC",
      "datastore": {
        "complete_kernel_version": "V500R002C10SPC610",
        "complete_version": "V2.0-2.7.2",
        "target_version": "V2.0-3.208.0",
        "type": "GaussDB",
        "version": "V2.0-2.7"
      },
      "db_user_name": "root",
      "disk_encryption_id": "24ae42b5-4009-4ea2-b66a-0b211e424dab",
      "disk_usage": "0.9890",
      "enterprise_project_id": "6e76681b-a2f5-4c5f-97c5-ba4fd3c0dfb2",
      "flavor_info": {
        "mem": 16,
        "vcpu": 2
      },
      "flavor_ref": "gaussdb.opengauss.ee.dn.m6.large.8.in",
      "ha": {
        "consistency": "strong",
        "replication_mode": "sync"
      },
      "id": "b331ed66cc3249f78bc20737308c01f4in14",
      "instance_mode": "enterprise",
      "maintenance_window": "18:00-22:00",
      "mysql_compatibility": {
        "port": 3306
      },
      "name": "gauss-9e88",
      "nodes": [
        {
          "availability_zone": "az2xahz",
          "component_names": "cn_5001:",
          "id": "02ebf757aaf94074855f49cc6e0e4712no14",
          "name": "gauss-9e88_gaussdbv5cn_2",
          "role": "master",
          "status": "ACTIVE"
        },
        {
          "availability_zone": "az2xahz",
          "component_names": "cn_5002:",
          "id": "0a87b8ecbfeb46aba1409cfc0f0d5c34no14",
          "name": "gauss-9e88_gaussdbv5cn_0",
          "role": "master",
          "status": "ACTIVE"
        },
        {
          "availability_zone": "az2xahz",
          "component_names": "dn_6003:60073",
          "id": "2d9fec1ab3834936b074d63acf48b1f2no14",
          "name": "gauss-9e88_gaussdbv5dn3_2",
          "role": "master",
          "status": "ACTIVE"
        },
        {
          "availability_zone": "az2xahz",
          "component_names": "dn_6001:60011",
          "id": "48bb08a2d635435891ac0caa1c0bf2e3no14",
          "name": "gauss-9e88_gaussdbv5dn1_0",
          "role": "master",
          "status": "ACTIVE"
        },
        {
          "availability_zone": "az2xahz",
          "component_names": "dn_6002:60011",
          "id": "5df830f652204827ada32f8bc28b107eno14",
          "name": "gauss-9e88_gaussdbv5dn1_1",
          "role": "slave",
          "status": "ACTIVE"
        },
        {
          "availability_zone": "az2xahz",
          "component_names": "cn_5003:",
          "id": "8a97a246cee841b38c5b47290d4c9c38no14",
          "name": "gauss-9e88_gaussdbv5cn_1",
          "role": "master",
          "status": "ACTIVE"
        },
        {
          "availability_zone": "az2xahz",
          "component_names": "dn_6004:60042",
          "id": "8c1a3f8eecca4d9e9974a868bb6dd942no14",
          "name": "gauss-9e88_gaussdbv5dn2_0",
          "role": "master",
          "status": "ACTIVE"
        },
        {
          "availability_zone": "az2xahz",
          "component_names": "dn_6005:60073",
          "id": "9bd0c80b8a684cc9bd7d99dd5adffb07no14",
          "name": "gauss-9e88_gaussdbv5dn3_1",
          "role": "slave",
          "status": "ACTIVE"
        },
        {
          "availability_zone": "az2xahz",
          "component_names": "dn_6006:60011",
          "id": "9e2a3cd541e249d4af5aa57c5d3a7f39no14",
          "name": "gauss-9e88_gaussdbv5dn1_2",
          "role": "slave",
          "status": "ACTIVE"
        },
        {
          "availability_zone": "az2xahz",
          "component_names": "dn_6007:60042",
          "id": "b046d28989ec4ae5a1a9ab20fe65f248no14",
          "name": "gauss-9e88_gaussdbv5dn2_2",
          "role": "slave",
          "status": "ACTIVE"
        },
        {
          "availability_zone": "az2xahz",
          "component_names": "dn_6008:60073",
          "id": "b614cc12fd3742dbb230245f88a7bf00no14",
          "name": "gauss-9e88_gaussdbv5dn3_0",
          "role": "slave",
          "status": "ACTIVE"
        },
        {
          "availability_zone": "az2xahz",
          "component_names": "dn_6009:60042",
          "id": "caba8e88c3c84ae58202f1f589490611no14",
          "name": "gauss-9e88_gaussdbv5dn2_1",
          "role": "slave",
          "status": "ACTIVE"
        }
      ],
      "order_id": "CS2101150917EUW8N",
      "port": 8000,
      "private_ips": [
        "192.168.28.81 / 192.168.27.52 / 192.168.16.253"
      ],
      "public_ips": [],
      "region": "cn-xianhz-1",
      "replice_num": 3,
      "security_group_id": "2dcfd40a-8f32-46b8-8a47-6cfab5eba163",
      "status": "ACTIVE",
      "subnet_id": "300036af-a92f-4e9e-8e9f-7d20e7878b05",
      "switch_strategy": "Reliability",
      "time_zone": "UTC+08:00",
      "type": "enterprise",
      "updated": "2021-01-15 02:05:03 UTC",
      "volume": {
        "size": 120,
        "type": "ULTRAHIGH"
      },
      "vpc_id": "5f84a5c4-2f93-41de-8359-d7acedb585cc"
    },
    {
      "backup_strategy": {
        "keep_days": 7,
        "start_time": "18:00-19:00"
      },
      "charge_info": {
        "charge_mode": "prePaid"
      },
      "created": "2021-01-08 09:18:27 UTC",
      "datastore": {
        "complete_kernel_version": "V500R002C10SPC610",
        "complete_version": "V2.0-2.7.2",
        "hotfix_version_infos": [
          {
            "upgrade_finished_time": "2020-12-23 03:21:41 UTC",
            "version": "V2.0-2.7.2.1"
          },
          {
            "upgrade_finished_time": "2020-12-23 03:22:41 UTC",
            "version": "V2.0-2.7.2.2"
          }
        ],
        "target_version": "V2.0-3.208.0",
        "type": "GaussDB",
        "version": "V2.0-2.7"
      },
      "db_user_name": "root",
      "disk_usage": "1.0000",
      "enterprise_project_id": "0",
      "flavor_info": {
        "mem": 16,
        "vcpu": 2
      },
      "flavor_ref": "gaussdb.opengauss.ee.dn.m6.large.8.in",
      "ha": {
        "consistency": "strong",
        "replication_mode": "sync"
      },
      "id": "226b4afcfcc84c86bf1b9cb345d3b00fin14",
      "instance_mode": "enterprise",
      "maintenance_window": "18:00-22:00",
      "mysql_compatibility": {
        "port": 3306
      },
      "name": "UTS-gauss-ad53-2C3D",
      "nodes": [
        {
          "availability_zone": "az2xahz",
          "component_names": "dn_6009:60072",
          "id": "07538a1def584cee99e2a5685eeab36ano14",
          "name": "UTS-gauss-ad53-2C3D_gaussdbv5dn3_1",
          "role": "slave",
          "status": "ACTIVE"
        },
        {
          "availability_zone": "az2xahz",
          "component_names": "dn_6008:60042",
          "id": "21f41baba1e2454f82331b7cb5aeabe5no14",
          "name": "UTS-gauss-ad53-2C3D_gaussdbv5dn1_2",
          "role": "master",
          "status": "ACTIVE"
        },
        {
          "availability_zone": "az2xahz",
          "component_names": "dn_6007:60011",
          "id": "2909771a3b3e4e3998f9388e77d22391no14",
          "name": "UTS-gauss-ad53-2C3D_gaussdbv5dn1_0",
          "role": "slave",
          "status": "ACTIVE"
        },
        {
          "availability_zone": "az2xahz",
          "component_names": "dn_6006:60042",
          "id": "2bd9a90a5da242a6b0743a7f597f6106no14",
          "name": "UTS-gauss-ad53-2C3D_gaussdbv5dn2_2",
          "role": "master",
          "status": "ACTIVE"
        },
        {
          "availability_zone": "az2xahz",
          "component_names": "dn_6005:60072",
          "id": "77092f1dadb74d3ea13d28269cdd3590no14",
          "name": "UTS-gauss-ad53-2C3D_gaussdbv5dn3_2",
          "role": "master",
          "status": "ACTIVE"
        },
        {
          "availability_zone": "az2xahz",
          "component_names": "dn_6004:60072",
          "id": "a46bfaa6d5a24355a60fce7432b964cano14",
          "name": "UTS-gauss-ad53-2C3D_gaussdbv5dn3_0",
          "role": "slave",
          "status": "ACTIVE"
        },
        {
          "availability_zone": "az2xahz",
          "component_names": "dn_6003:60042",
          "id": "aa5277736f3844e2a7adeb9de529e2b1no14",
          "name": "UTS-gauss-ad53-2C3D_gaussdbv5dn2_1",
          "role": "slave",
          "status": "ACTIVE"
        },
        {
          "availability_zone": "az2xahz",
          "component_names": "cn_5002:",
          "id": "b1d798e4ea7344dfa95032984bc6cfd7no14",
          "name": "UTS-gauss-ad53-2C3D_gaussdbv5cn_1",
          "role": "master",
          "status": "ACTIVE"
        },
        {
          "availability_zone": "az2xahz",
          "component_names": "dn_6002:60011",
          "id": "b9a46540186f4c0781eabaa2a79594cbno14",
          "name": "UTS-gauss-ad53-2C3D_gaussdbv5dn1_1",
          "role": "slave",
          "status": "ACTIVE"
        },
        {
          "availability_zone": "az2xahz",
          "component_names": "dn_6001:60042",
          "id": "d283813030364060ab64371d50294977no14",
          "name": "UTS-gauss-ad53-2C3D_gaussdbv5dn2_0",
          "role": "slave",
          "status": "ACTIVE"
        },
        {
          "availability_zone": "az2xahz",
          "component_names": "cn_5001:",
          "id": "eb7bce29b2284cd290405eaddc1b1a1eno14",
          "name": "UTS-gauss-ad53-2C3D_gaussdbv5cn_0",
          "role": "master",
          "status": "FAILED"
        }
      ],
      "order_id": "CS21010817315KY81",
      "port": 8000,
      "private_ips": [
        "192.168.30.44 / 192.168.29.231"
      ],
      "public_ips": [
        "10.154.217.248"
      ],
      "region": "cn-xianhz-1",
      "security_group_id": "2dcfd40a-8f32-46b8-8a47-6cfab5eba163",
      "status": "ACTIVE",
      "subnet_id": "300036af-a92f-4e9e-8e9f-7d20e7878b05",
      "switch_strategy": "Reliability",
      "time_zone": "UTC+08:00",
      "type": "enterprise",
      "updated": "2021-01-14 13:25:03 UTC",
      "volume": {
        "size": 120,
        "type": "ULTRAHIGH"
      },
      "vpc_id": "5f84a5c4-2f93-41de-8359-d7acedb585cc"
    },
    {
      "backup_strategy": {
        "keep_days": 7,
        "start_time": "16:00-17:00"
      },
      "charge_info": {
        "charge_mode": "postPaid"
      },
      "created": "2020-12-23 03:21:41 UTC",
      "datastore": {
        "complete_kernel_version": "V500R002C10SPC610",
        "complete_version": "V2.0-2.7.2",
        "hotfix_version_infos": [
          {
            "upgrade_finished_time": "2020-12-23 03:21:41 UTC",
            "version": "V2.0-2.7.2.1"
          },
          {
            "upgrade_finished_time": "2020-12-23 03:22:41 UTC",
            "version": "V2.0-2.7.2.2"
          }
        ],
        "target_version": "V2.0-3.208.0",
        "type": "GaussDB",
        "version": "V2.0-2.7"
      },
      "db_user_name": "root",
      "disk_usage": "0.9940",
      "enterprise_project_id": "0",
      "flavor_info": {
        "mem": 16,
        "vcpu": 2
      },
      "flavor_ref": "gaussdb.opengauss.ee.dn.m6.large.8.in",
      "ha": {
        "replication_mode": "sync"
      },
      "id": "706c65c3dd7d497ab16f5b3a113690abin14",
      "instance_mode": "enterprise",
      "maintenance_window": "18:00-22:00",
      "mysql_compatibility": {
        "port": 3306
      },
      "name": "UTS-gauss-7362",
      "nodes": [
        {
          "availability_zone": "az2xahz",
          "component_names": "dn_6003:60011",
          "id": "25b7f16ee4084b7884d52f1bdfab4e68no14",
          "name": "UTS-gauss-7362_gaussdbv5dn1_2",
          "role": "master",
          "status": "ACTIVE"
        },
        {
          "availability_zone": "az2xahz",
          "component_names": "cn_5001:",
          "id": "ad6f02f31744422fa8ce487e81c9e7afno14",
          "name": "UTS-gauss-7362_gaussdbv5cn_0",
          "role": "master",
          "status": "ACTIVE"
        },
        {
          "availability_zone": "az2xahz",
          "component_names": "dn_6002:60011",
          "id": "b30c56582bf44a548e3bb5b5af6c4773no14",
          "name": "UTS-gauss-7362_gaussdbv5dn1_1",
          "role": "slave",
          "status": "ACTIVE"
        },
        {
          "availability_zone": "az2xahz",
          "component_names": "dn_6001:60011",
          "id": "f79ea0600cba42b2888bd9bd67e52a79no14",
          "name": "UTS-gauss-7362_gaussdbv5dn1_0",
          "role": "slave",
          "status": "ACTIVE"
        }
      ],
      "port": 8000,
      "private_ips": [
        "192.168.26.70"
      ],
      "public_ips": [],
      "region": "cn-xianhz-1",
      "replice_num": 3,
      "security_group_id": "2dcfd40a-8f32-46b8-8a47-6cfab5eba163",
      "status": "ACTIVE",
      "subnet_id": "300036af-a92f-4e9e-8e9f-7d20e7878b05",
      "switch_strategy": "Reliability",
      "time_zone": "UTC+08:00",
      "type": "enterprise",
      "updated": "2021-01-15 02:32:13 UTC",
      "volume": {
        "size": 80,
        "type": "ULTRAHIGH"
      },
      "vpc_id": "5f84a5c4-2f93-41de-8359-d7acedb585cc"
    },
    {
      "backup_strategy": {
        "keep_days": 7,
        "start_time": "18:00-19:00"
      },
      "charge_info": {
        "charge_mode": "postPaid"
      },
      "created": "2020-12-03 14:28:53 UTC",
      "datastore": {
        "complete_kernel_version": "V500R002C10SPC610",
        "complete_version": "V2.0-2.7.2",
        "hotfix_version_infos": [
          {
            "upgrade_finished_time": "2020-12-23 03:21:41 UTC",
            "version": "V2.0-2.7.2.1"
          },
          {
            "upgrade_finished_time": "2020-12-23 03:22:41 UTC",
            "version": "V2.0-2.7.2.2"
          }
        ],
        "target_version": "V2.0-3.208.0",
        "type": "GaussDB",
        "version": "V2.0-2.7"
      },
      "db_user_name": "root",
      "disk_usage": "1.0000",
      "enterprise_project_id": "0",
      "flavor_info": {
        "mem": 16,
        "vcpu": 2
      },
      "flavor_ref": "gaussdb.opengauss.ee.dn.m6.large.8.in",
      "ha": {
        "replication_mode": "sync"
      },
      "id": "4ad42d079a3948d88c28d6236211b21ein14",
      "instance_mode": "basic",
      "maintenance_window": "18:00-22:00",
      "mysql_compatibility": {
        "port": 3306
      },
      "name": "UTS-gauss-4336",
      "nodes": [
        {
          "availability_zone": "az1xahz",
          "component_names": "dn_6001:60011",
          "id": "254dbda6f03643519ad64b39481bd11cno14",
          "name": "UTS-gauss-4336_gaussdbv5dn1_2",
          "role": "master",
          "status": "ACTIVE"
        },
        {
          "availability_zone": "az1xahz",
          "component_names": "dn_6002:60011",
          "id": "6ad76d4db26443c2a93b280739a31558no14",
          "name": "UTS-gauss-4336_gaussdbv5dn1_1",
          "role": "slave",
          "status": "ACTIVE"
        },
        {
          "availability_zone": "az1xahz",
          "component_names": "cn_5001:",
          "id": "9fdebf821bdf444a8689b19c0ff588ceno14",
          "name": "UTS-gauss-4336_gaussdbv5cn_0",
          "role": "master",
          "status": "FAILED"
        },
        {
          "availability_zone": "az1xahz",
          "component_names": "cn_5002:",
          "id": "dd64bdbc02a542d88823b1582f772d25no14",
          "name": "UTS-gauss-4336_gaussdbv5cn_1",
          "role": "master",
          "status": "ACTIVE"
        },
        {
          "availability_zone": "az1xahz",
          "component_names": "dn_6001:60011",
          "id": "de3c41461045466faf6c2b96eb709540no14",
          "name": "UTS-gauss-4336_gaussdbv5dn1_0",
          "role": "slave",
          "status": "ACTIVE"
        }
      ],
      "port": 8000,
      "private_ips": [
        "192.168.30.93 / 192.168.29.232"
      ],
      "public_ips": [],
      "region": "cn-xianhz-1",
      "security_group_id": "2dcfd40a-8f32-46b8-8a47-6cfab5eba163",
      "status": "ACTIVE",
      "subnet_id": "300036af-a92f-4e9e-8e9f-7d20e7878b05",
      "switch_strategy": "Reliability",
      "time_zone": "UTC+08:00",
      "type": "enterprise",
      "updated": "2021-01-14 13:20:10 UTC",
      "volume": {
        "size": 40,
        "type": "ULTRAHIGH"
      },
      "vpc_id": "5f84a5c4-2f93-41de-8359-d7acedb585cc"
    }
  ],
  "total_count": 4
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
