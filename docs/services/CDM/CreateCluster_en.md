# CreateCluster

This API is used to create a cluster.

- Service: CDM (CDM)
- API Version: v1
- Request: `POST /v1.1/{{project_id}}/clusters`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    required    string    header    Request language
  --cluster.name
    required    string    body    Cluster name
  --cluster.vpcId
    required    string    body    VPC ID, which is used for configuring a network for the cluster.
  --auto_remind
    optional    boolean    body    Whether to enable message notification. If you enable this function, you can configure a maximum of five mobile numbers or email addresses. You will be notified of table/file migration job failures and EIP exceptions by SMS message or email.
  --cluster.datastore.type
    optional    string    body    Type. Generally, the value is **cdm**.
  --cluster.datastore.version
    optional    string    body    Cluster version
  --cluster.extended_properties.resourceId
    optional    string    body    Resource ID
  --cluster.extended_properties.trial
    optional    string    body    Whether the cluster is a trial cluster
  --cluster.extended_properties.workSpaceId
    optional    string    body    Workspace ID
  --cluster.instances.[N].availability_zone
    optional    string    body    AZ where a cluster is located
  --cluster.instances.[N].flavorRef
    optional    string    body    Instance flavor
    - **a79fd5ae-1833-448a-88e8-3ea2b913e1f6**: cdm.small with 2 vCPUs and 4 GB memory applicable to Proof of Concept (PoC) verification and development and tests 
    - **fb8fe666-6734-4b11-bc6c-43d11db3c745**: cdm.medium with 4 vCPUs and 8 GB memory applicable to the migration of a single database table with fewer than 10 million pieces of data
    - **5ddb1071-c5d7-40e0-a874-8a032e81a697**: cdm.large with 8 vCPUs and 16 GB memory applicable to the migration of a single database table with 10 million or more pieces of data
    - **6ddb1072-c5d7-40e0-a874-8a032e81a698**: cdm.xlarge with 16 vCPUs and 32 GB memory applicable to the migration of terabytes of data requiring 10GE bandwidth
  --cluster.instances.[N].nics.[N].net-id
    optional    string    body    Subnet ID
  --cluster.instances.[N].nics.[N].securityGroupId
    optional    string    body    Security group ID
  --cluster.instances.[N].type
    optional    string    body    Node type. Currently, only **cdm** is available.
  --cluster.isAutoOff
    optional    boolean    body    Whether to enable auto shutdown. The auto shutdown and scheduled startup/shutdown functions cannot be enabled at the same time. When auto shutdown is enabled, if no job is running in the cluster and no scheduled job is available, a cluster will be automatically shut down 15 minutes after it starts running, which reduces costs for you.
  --cluster.isScheduleBootOff
    optional    boolean    body    Whether to enable scheduled startup/shutdown. The scheduled startup/shutdown and auto shutdown functions cannot be enabled at the same time.
  --cluster.scheduleBootTime
    optional    string    body    Time for scheduled startup of a CDM cluster. The CDM cluster starts at this time every day.
  --cluster.scheduleOffTime
    optional    string    body    Time for scheduled shutdown of a CDM cluster. The CDM cluster shuts down directly at this time every day without waiting for unfinished jobs to complete.
  --cluster.sys_tags.[N].key
    optional    string    body    The value is fixed at **_sys_enterprise_project_id**.
  --cluster.sys_tags.[N].value
    optional    string    body    Enterprise project ID
  --email
    optional    string    body    Email address for receiving notifications
  --phone_num
    optional    string    body    Mobile number for receiving notifications
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDM CreateCluster --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDM CreateCluster --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auto_remind": false,
    "cluster": {
      "datastore": {
        "type": "string",
        "version": "string"
      },
      "extended_properties": {
        "resourceId": "string",
        "trial": "string",
        "workSpaceId": "string"
      },
      "instances": [
        {
          "availability_zone": "cn-north-1b",
          "flavorRef": "a79fd5ae-1833-448a-88e8-3ea2b913e1f6",
          "nics": [
            {
              "net-id": "2d120298-6130-44d4-a438-454912fff901",
              "securityGroupId": "c37852d2-2d12-41cb-af47-65c80e995c80"
            }
          ],
          "type": "cdm"
        }
      ],
      "isAutoOff": false,
      "isScheduleBootOff": false,
      "name": "cdm-ab82",
      "scheduleBootTime": "",
      "scheduleOffTime": "",
      "sys_tags": [
        {
          "key": "_sys_enterprise_project_id",
          "value": "1ce45885-4033-40d2-bdde-d4dbaceb387d"
        }
      ],
      "vpcId": "67c06084-2212-4242-bcd4-d2144c2385a9"
    },
    "email": "123@huawei.com",
    "phone_num": "138xxxx8888"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDM CreateCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  name
    string    Cluster name
  id
    string    Cluster ID
  task.id
    string    Task ID
  task.name
    string    Task name
  datastore.type
    string    Type. Generally, the value is **cdm**.
  datastore.version
    string    Cluster version
  instances.[N].id
    string    Node VM ID
  instances.[N].name
    string    Name of the VM on the node
  instances.[N].type
    string    Node type. Currently, only **cdm** is available.
  instances.[N].shard_id
    string    Shard ID
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "datastore": {
    "type": "cdm",
    "version": "2.9.1.100"
  },
  "id": "befc862c-9286-46a0-a1d6-300d98b63aad",
  "instances": [
    {
      "id": "b2672e7d-2faf-423f-96bb-0664cd743cfd",
      "name": "cdm-4ef213-cdm-dn-1-1",
      "shard_id": "dn-1",
      "type": "cdm"
    }
  ],
  "name": "cdm-4ef213",
  "task": {
    "id": "2c9080047f1b1185017f1ef6ad0500ac",
    "name": "rdsCreateBackupJob"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
