# CreateKafkaReassignmentTask

This API is used to submit a partition reassignment task for a Kafka instance. If the task is successfully submitted, its job ID is returned.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `POST /v2/{{project_id}}/kafka/instances/{{instance_id}}/reassign`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --reassignments.[N].topic
    required    string    body    Topic name
  --execute_at
    optional    integer    body    **Definition**
    Schedule time. The value is a UNIX timestamp, in ms.
    **Constraints**
    [N/A](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,dt,ax,sbc,hk_sbc,srg,fcs,cmcc)[Huawei Cloud Stack does not support this parameter.](tag:hcs)
  --is_schedule
    optional    boolean    body    **Definition**
    Whether to schedule the task. If no, the **is_schedule** and **execute_at** fields can be left empty. If yes, **is_schedule** is true and **execute_at** must be specified.
    **Constraints**
    [N/A](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,dt,ax,sbc,hk_sbc,srg,fcs,cmcc)[Huawei Cloud Stack does not support this parameter.](tag:hcs)
  --reassignments.[N].assignment.[N].partition
    optional    integer    body    Partition number in manual assignment.
  --reassignments.[N].assignment.[N].partition_brokers.[N]
    optional    array<integer>    body    List of brokers to be assigned to a partition in manual assignment.
  --reassignments.[N].brokers.[N]
    optional    array<integer>    body    List of brokers to which partitions are reassigned. This parameter is mandatory in automatic assignment.
  --reassignments.[N].replication_factor
    optional    integer    body    Replication factor, which can be specified in automatic assignment.
  --throttle
    optional    integer    body    Partition reassignment threshold.
  --time_estimate
    optional    boolean    body    **Definition**
    Set **true** to perform time estimation tasks and **false** to perform partition reassignment tasks.
    **Constraints**
    [N/A](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,dt,ax,sbc,hk_sbc,srg,fcs,cmcc)[Huawei Cloud Stack does not support this parameter.](tag:hcs)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Kafka CreateKafkaReassignmentTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka CreateKafkaReassignmentTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "execute_at": 0,
    "is_schedule": true,
    "reassignments": [
      {
        "assignment": [
          {
            "partition": 0,
            "partition_brokers": [
              {}
            ]
          }
        ],
        "brokers": [
          {}
        ],
        "replication_factor": 3,
        "topic": "topic-1513476102"
      }
    ],
    "throttle": 10000000,
    "time_estimate": true
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Kafka CreateKafkaReassignmentTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID. Only **job_id** is returned for a partition reassignment task.
  reassignment_time
    integer    Estimated time, in seconds. Only **reassignment_time** is returned for a time estimation task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "8a2c259182ab0e9d0182ab1882560009"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
