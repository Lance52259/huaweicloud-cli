# ListSubscriptions

This API is used to query subscriptions of a DB instance.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/replication/subscriptions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
  --is_cloud
    optional    boolean    query    Source of the subscriber.
    true: The subscriber is a cloud instance.
    false: The subscriber is not a cloud instance.
    null: All subscriptions are queried.
  --limit
    optional    integer    query    Number of records returned by a query.
  --offset
    optional    integer    query    Index offset. The query starts from the next piece of data indexed by this parameter.
  --publication_id
    optional    string    query    Publication ID.
  --publication_name
    optional    string    query    Publication name (fuzzy match).
  --subscription_db_name
    optional    string    query    Subscription database name (fuzzy match).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListSubscriptions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListSubscriptions --skeleton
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
    "is_cloud": true,
    "limit": 1,
    "offset": 1,
    "publication_id": "value",
    "publication_name": "value",
    "subscription_db_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListSubscriptions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "subscriptions": [
    {
      "id": "0ed50e2f-6358-4e95-b3c6-199a11a35609",
      "is_cloud": true,
      "job_schedule": {
        "daily_frequency": {
          "active_start_time": "02:00:00",
          "freq_subday_type": "once"
        },
        "duration": {
          "active_end_date": "2099-12-31",
          "active_start_date": "1970-01-02"
        },
        "frequency": {
          "freq_interval": 1,
          "freq_type": "daily"
        },
        "id": "8c01f1e3-3e09-4d2d-a5d9-8f754fc0277f"
      },
      "publication_id": "37af1c72-af84-460c-bf93-be6913e4ad1b",
      "publication_name": "pub_dbtest0103a",
      "publication_subscription": {
        "subscription_instance_id": "d2bd5708ad624988a54e02fd5fa0c705in04",
        "subscription_instance_ip": "172.168.11.22",
        "subscription_instance_name": "rds-instance-0102"
      },
      "status": "normal",
      "subscription_database": "sub_database",
      "subscription_type": "push"
    },
    {
      "id": "83e3e2e7-2610-4890-b4c9-fa2cb924a90e",
      "is_cloud": false,
      "job_schedule": {
        "daily_frequency": {
          "active_start_time": "02:00:00",
          "freq_subday_type": "once"
        },
        "duration": {
          "active_end_date": "2099-12-31",
          "active_start_date": "1970-01-02"
        },
        "frequency": {
          "freq_interval": 1,
          "freq_type": "daily"
        },
        "id": "8c01f1e3-3e09-4d2d-a5d9-8f754fc0277f"
      },
      "publication_id": "37af1c72-af84-460c-bf93-be6913e4ad1b",
      "publication_name": "pub_dbtest0103a",
      "publication_subscription": {
        "subscription_instance_id": "baaede94ce354dbfa8eeef7d99550ed4in04",
        "subscription_instance_ip": "192.168.0.1",
        "subscription_instance_name": "local-instance-0102"
      },
      "status": "normal",
      "subscription_database": "sub_local_database",
      "subscription_type": "push"
    }
  ]
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
