# ShowMrsFlavors

Querying Available Specifications of an MRS Cluster Version

- Service: MRS (MRS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/metadata/version/{{version_name}}/available-flavor`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --version_name
    required    string    path    MRS cluster version. Multi-version query is not supported, for example, MRS 3.1.0. (If the request client does not support automatic escape, escape the space to %20, for example, MRS %203.1.0.)
  --availability_zone
    optional    string    query    AZ ID，which is used to query the available specifications of a specified AZ.
```

## Examples

```bash
hcloud MRS ShowMrsFlavors/v2 --cli-profile=profileName --project_id=value --version_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  available_flavors.[N].az_code
    string    AZ code
  available_flavors.[N].az_name
    string    AZ name
  available_flavors.[N].core.[N].flavor_name
    string    Name of the specifications
  available_flavors.[N].master.[N].flavor_name
    string    Name of the specifications
  available_flavors.[N].task.[N].flavor_name
    string    Name of the specifications
  version_name
    string    Version name
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "available_flavors": [
    {
      "az_code": "az-1a",
      "az_name": "AZ1",
      "core": [
        {
          "flavor_name": "Si3.4xlarge.4"
        },
        {
          "flavor_name": "m3.8xlarge.8"
        },
        {
          "flavor_name": "c6.xlarge.4"
        },
        {
          "flavor_name": "m6.xlarge.8"
        }
      ],
      "master": [
        {
          "flavor_name": "Si3.4xlarge.4"
        },
        {
          "flavor_name": "m3.8xlarge.8"
        },
        {
          "flavor_name": "c6.xlarge.4"
        },
        {
          "flavor_name": "m6.xlarge.8"
        }
      ],
      "task": [
        {
          "flavor_name": "Si3.4xlarge.4"
        },
        {
          "flavor_name": "m3.8xlarge.8"
        },
        {
          "flavor_name": "c6.xlarge.4"
        },
        {
          "flavor_name": "m6.xlarge.8"
        }
      ]
    },
    {
      "az_code": "az-1b",
      "az_name": "AZ2",
      "core": [
        {
          "flavor_name": "Si3.4xlarge.4"
        },
        {
          "flavor_name": "m3.8xlarge.8"
        },
        {
          "flavor_name": "c6.xlarge.4"
        },
        {
          "flavor_name": "m6.xlarge.8"
        }
      ],
      "master": [
        {
          "flavor_name": "Si3.4xlarge.4"
        },
        {
          "flavor_name": "m3.8xlarge.8"
        },
        {
          "flavor_name": "c6.xlarge.4"
        },
        {
          "flavor_name": "m6.xlarge.8"
        }
      ],
      "task": [
        {
          "flavor_name": "Si3.4xlarge.4"
        },
        {
          "flavor_name": "m3.8xlarge.8"
        },
        {
          "flavor_name": "c6.xlarge.4"
        },
        {
          "flavor_name": "m6.xlarge.8"
        }
      ]
    },
    {
      "az_code": "az-1c",
      "az_name": "AZ3",
      "core": [
        {
          "flavor_name": "Si3.4xlarge.4"
        },
        {
          "flavor_name": "m3.8xlarge.8"
        },
        {
          "flavor_name": "c6.xlarge.4"
        },
        {
          "flavor_name": "m6.xlarge.8"
        }
      ],
      "master": [
        {
          "flavor_name": "Si3.4xlarge.4"
        },
        {
          "flavor_name": "m3.8xlarge.8"
        },
        {
          "flavor_name": "c6.xlarge.4"
        },
        {
          "flavor_name": "m6.xlarge.8"
        }
      ],
      "task": [
        {
          "flavor_name": "Si3.4xlarge.4"
        },
        {
          "flavor_name": "m3.8xlarge.8"
        },
        {
          "flavor_name": "c6.xlarge.4"
        },
        {
          "flavor_name": "m6.xlarge.8"
        }
      ]
    }
  ],
  "version_name": "MRS 3.1.0"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
