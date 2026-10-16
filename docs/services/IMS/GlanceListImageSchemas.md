# GlanceListImageSchemas

该接口主要用于查询镜像列表视图，通过该接口用户可以了解到镜像列表的详细情况和数据结构。

- 云服务：IMS（IMS）
- 接口版本：v2
- 请求方式：`GET /v2/schemas/images`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud IMS GlanceListImageSchemas --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    视图名称。
  properties
    object    镜像属性说明，主要是对基础属性的说明，包含每个属性的取值类型、用途等。
  links.[N].href
    string    域名
  links.[N].rel
    string    域名描述
```

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
