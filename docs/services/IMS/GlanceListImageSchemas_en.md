# GlanceListImageSchemas

This API is used to query an image list schema, which allows you to know details about and the data structure of the image list.

- Service: IMS (IMS)
- API Version: v2
- Request: `GET /v2/schemas/images`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud IMS GlanceListImageSchemas --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    Specifies the schema name.
  properties
    object    Describes basic image attributes, including the type and usage of each attribute.
  links.[N].href
    string    Specifies the domain name.
  links.[N].rel
    string    Specifies the domain name description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "links": [
    {
      "href": "{first}",
      "rel": "first"
    },
    {
      "href": "{next}",
      "rel": "next"
    },
    {
      "href": "{schema}",
      "rel": "describedby"
    }
  ],
  "name": "images",
  "properties": {
    "first": {
      "type": "string"
    },
    "images": {
      "items": {
        "additionalProperties": {
          "type": "String"
        },
        "links": [
          {
            "href": "{self}",
            "rel": "self"
          },
          {
            "href": "{file}",
            "rel": "enclosure"
          },
          {
            "href": "{schema}",
            "rel": "describedby"
          }
        ],
        "name": "image",
        "properties": {
          "architecture": {
            "description": "Operating system architecture as specified in http://docs.openstack.org/trunk/openstack-compute/admin/content/adding-images.html",
            "is_base": false,
            "type": "string"
          },
          "checksum": {
            "description": "md5 hash of image contents. (READ-ONLY)",
            "maxLength": 32,
            "type": "string"
          },
          "container_format": {
            "description": "Format of the container",
            "enum": [
              "ami",
              "ari",
              "aki",
              "bare",
              "ovf",
              "ova"
            ],
            "type": "string"
          },
          "created_at": {
            "description": "Date and time of image registration (READ-ONLY)",
            "type": "string"
          },
          "direct_url": {
            "description": "URL to access the image file kept in external store (READ-ONLY)",
            "type": "string"
          },
          "disk_format": {
            "description": "Format of the disk",
            "enum": [
              "ami",
              "ari",
              "aki",
              "vhd",
              "vmdk",
              "raw",
              "qcow2",
              "vdi",
              "iso",
              "zvhd",
              "zvhd2"
            ],
            "type": "string"
          },
          "file": {
            "description": "(READ-ONLY)",
            "type": "string"
          },
          "id": {
            "description": "An identifier for the image",
            "pattern": "^([0-9a-fA-F]){8}-([0-9a-fA-F]){4}-([0-9a-fA-F]){4}-([0-9a-fA-F]){4}-([0-9a-fA-F]){12}$",
            "type": "string"
          },
          "instance_uuid": {
            "description": "ID of instance used to create this image.",
            "is_base": false,
            "type": "string"
          },
          "kernel_id": {
            "description": "ID of image stored in Glance that should be used as the kernel when booting an AMI-style image.",
            "is_base": false,
            "pattern": "^([0-9a-fA-F]){8}-([0-9a-fA-F]){4}-([0-9a-fA-F]){4}-([0-9a-fA-F]){4}-([0-9a-fA-F]){12}$",
            "type": "string"
          },
          "locations": {
            "description": "A set of URLs to access the image file kept in external store",
            "items": {
              "properties": {
                "metadata": {
                  "type": "object"
                },
                "url": {
                  "maxLength": 255,
                  "type": "string"
                }
              },
              "required": [
                "url",
                "metadata"
              ],
              "type": "object"
            },
            "type": "array"
          },
          "min_disk": {
            "description": "Amount of disk space (in GB) required to boot image.",
            "type": "integer"
          },
          "min_ram": {
            "description": "Amount of ram (in MB) required to boot image.",
            "type": "integer"
          },
          "name": {
            "description": "Descriptive name for the image",
            "maxLength": 255,
            "type": "string"
          },
          "os_distro": {
            "description": "Common name of operating system distribution as specified in http://docs.openstack.org/trunk/openstack-compute/admin/content/adding-images.html",
            "is_base": false,
            "type": "string"
          },
          "os_version": {
            "description": "Operating system version as specified by the distributor",
            "is_base": false,
            "type": "string"
          },
          "owner": {
            "description": "Owner of the image",
            "maxLength": 255,
            "type": "string"
          },
          "protected": {
            "description": "If true, image will not be deletable.",
            "type": "boolean"
          },
          "ramdisk_id": {
            "description": "ID of image stored in Glance that should be used as the ramdisk when booting an AMI-style image.",
            "is_base": false,
            "pattern": "^([0-9a-fA-F]){8}-([0-9a-fA-F]){4}-([0-9a-fA-F]){4}-([0-9a-fA-F]){4}-([0-9a-fA-F]){12}$",
            "type": "string"
          },
          "schema": {
            "description": "(READ-ONLY)",
            "type": "string"
          },
          "self": {
            "description": "(READ-ONLY)",
            "type": "string"
          },
          "size": {
            "description": "Size of image file in bytes (READ-ONLY)",
            "type": "integer"
          },
          "status": {
            "description": "Status of the image (READ-ONLY)",
            "enum": [
              "queued",
              "saving",
              "active",
              "killed",
              "deleted",
              "pending_delete"
            ],
            "type": "string"
          },
          "tags": {
            "description": "List of strings related to the image",
            "items": {
              "maxLength": 255,
              "type": "string"
            },
            "type": "array"
          },
          "updated_at": {
            "description": "Date and time of the last image modification (READ-ONLY)",
            "type": "string"
          },
          "virtual_size": {
            "description": "Virtual size of image in bytes (READ-ONLY)",
            "type": "integer"
          },
          "visibility": {
            "description": "Scope of image accessibility",
            "enum": [
              "public",
              "private"
            ],
            "type": "string"
          }
        }
      },
      "type": "array"
    },
    "next": {
      "type": "string"
    },
    "schema": {
      "type": "string"
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
