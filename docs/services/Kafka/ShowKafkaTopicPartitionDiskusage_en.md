# ShowKafkaTopicPartitionDiskusage

This API is used to query the disk usage of topics on brokers.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/topics/diskusage`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --minSize
    optional    string    query    Querying partitions by the used disk space. Options: 1 KB, 1 MB and 1 GB. Default value: 1 GB.
  --percentage
    optional    string    query    Querying partitions by the percentage of the used disk space.
  --top
    optional    string    query    **Definition**:
    Querying partitions by top disk usage.
    **Constraints**:
    N/A
    **Range**:
    1–1000
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Kafka ShowKafkaTopicPartitionDiskusage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka ShowKafkaTopicPartitionDiskusage --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "minSize": "value",
    "percentage": "value",
    "top": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Kafka ShowKafkaTopicPartitionDiskusage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  broker_list.[N].broker_name
    string    Broker name.
  broker_list.[N].data_disk_size
    string    Disk capacity.
  broker_list.[N].data_disk_use
    string    Used disk space.
  broker_list.[N].data_disk_free
    string    Remaining disk space.
  broker_list.[N].data_disk_use_percentage
    string    **Definition**
    Proportion of the used disk capacity.
    **Range**
    N/A
  broker_list.[N].status
    string    **Definition**
    Status.
    **Range**
    N/A
  broker_list.[N].topic_list.[N].size
    string    Disk usage.
  broker_list.[N].topic_list.[N].topic_name
    string    Topic name.
  broker_list.[N].topic_list.[N].topic_partition
    string    Partition.
  broker_list.[N].topic_list.[N].percentage
    number    Percentage of used disk space.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "broker_list": [
    {
      "broker_name": "broker-0",
      "data_disk_free": "63G",
      "data_disk_size": "66G",
      "data_disk_use": "53M",
      "data_disk_use_percentage": "1",
      "status": "Success get info",
      "topic_list": [
        {
          "percentage": 0.000017339533025568183,
          "size": "12K",
          "topic_name": "topic-test",
          "topic_partition": "2"
        },
        {
          "percentage": 0.000017339533025568183,
          "size": "12K",
          "topic_name": "__consumer_offsets",
          "topic_partition": "4"
        },
        {
          "percentage": 0.000017339533025568183,
          "size": "12K",
          "topic_name": "__consumer_offsets",
          "topic_partition": "3"
        },
        {
          "percentage": 0.000011559688683712121,
          "size": "8.0K",
          "topic_name": "__trace",
          "topic_partition": "6"
        },
        {
          "percentage": 0.000011559688683712121,
          "size": "8.0K",
          "topic_name": "__trace",
          "topic_partition": "4"
        },
        {
          "percentage": 0.000011559688683712121,
          "size": "8.0K",
          "topic_name": "__trace",
          "topic_partition": "2"
        },
        {
          "percentage": 0.000011559688683712121,
          "size": "8.0K",
          "topic_name": "__trace",
          "topic_partition": "0"
        },
        {
          "percentage": 0.000011559688683712121,
          "size": "8.0K",
          "topic_name": "topic-test",
          "topic_partition": "0"
        },
        {
          "percentage": 0.000011559688683712121,
          "size": "8.0K",
          "topic_name": "topic-1568537362",
          "topic_partition": "2"
        },
        {
          "percentage": 0.000011559688683712121,
          "size": "8.0K",
          "topic_name": "__consumer_offsets",
          "topic_partition": "7"
        }
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
