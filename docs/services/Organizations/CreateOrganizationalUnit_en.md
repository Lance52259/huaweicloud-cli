# CreateOrganizationalUnit

This API is used to create an OU in a root or a parent OU. An OU is a container of accounts. It enables you to group your accounts to apply policies based on your business requirements. This API can be called only from the organization's management account.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `POST /v1/organizations/organizational-units`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --name
    required    string    body    Name to be assigned to the new OU.
  --parent_id
    required    string    body    Unique ID of the root or OU in which you want to create a new OU.
  --tags.[N].key
    optional    string    body    Identifier or name of the tag key.
  --tags.[N].value
    optional    string    body    String value associated with the tag key. You can set the tag value to an empty string, but cannot set it to NULL.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Organizations CreateOrganizationalUnit --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Organizations CreateOrganizationalUnit --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "name": "string",
    "parent_id": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Organizations CreateOrganizationalUnit --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  organizational_unit.id
    string    Unique ID of an OU.
  organizational_unit.urn
    string    Uniform resource name of the OU.
  organizational_unit.name
    string    OU name.
  organizational_unit.created_at
    string    Time when the OU was created.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "organizational_unit": {
    "created_at": "2022-09-23T07:27:28Z",
    "id": "ou-fi0rv9jbjgc6nifokh65jjo8c24fnujv",
    "name": "autoOU0923152728692gqQc",
    "urn": "organizations::0a6d25d23900d45c0faac010e0fb4de0:ou:o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv/ou-fi0rv9jbjgc6nifokh65jjo8c24fnujv"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
