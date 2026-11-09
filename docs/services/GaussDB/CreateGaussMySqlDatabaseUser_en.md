# CreateGaussMySqlDatabaseUser

This API is used to create a database account for a TaurusDB instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/db-users`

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
  --users.[N].name
    required    string    body    Database username. The value can contain 1 to 32 characters, including letters, digits, and underscores (_).
  --users.[N].password
    required    string    body    Password of the database user. The password must be different from the user name and cannot be empty. The password must contain at least three types of the following characters: uppercase letters, lowercase letters, digits, and special characters ~!@#$ %^*-_=+?,()&. The password contains 8 to 32 characters.
    You are advised to enter a strong password to improve security and prevent security risks such as brute force cracking.
  --users.[N].comment
    optional    string    body    Database description. The value can contain a maximum of 512 characters. It cannot contain carriage returns or any of the following special characters: !<"='>&
    
    This parameter is only available for instances whose kernel version is 2.0.13.0 or later. To use this parameter, upgrade the kernel version.
  --users.[N].databases.[N].name
    optional    string    body    Database name.
  --users.[N].databases.[N].readonly
    optional    boolean    body    Whether the database is read-only.
    - **true**: read-only
    - **false**: read/write
  --users.[N].hosts.[N]
    optional    array<string>    body    Host IP address. The default value is **%**, indicating that all IP addresses are allowed to access your TaurusDB instance. If the IP address is set to **10.10.10.%**, all IP addresses in the subnet 10.10.10.*X* are allowed to access your TaurusDB instance. You can add up to 50 IP addresses and separate them with commas (,), for example, **192.168.0.1,172.16.213.9** (no spaces before and after the comma).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB CreateGaussMySqlDatabaseUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB CreateGaussMySqlDatabaseUser --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "users": [
      {
        "comment": "string",
        "databases": [
          {
            "name": "string",
            "readonly": true
          }
        ],
        "hosts": [
          {}
        ],
        "name": "string",
        "password": "string"
      }
    ]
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
hcloud GaussDB CreateGaussMySqlDatabaseUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  job_id
    string    ID of the task for creating a database user.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "job_id": "dff1d289-4d03-4942-8b9f-463ea07c000d"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
