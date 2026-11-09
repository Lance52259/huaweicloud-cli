# UpdateServer

修改云服务器信息，目前支持修改云服务器名称及描述和hostname。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`PUT /v1/{{project_id}}/cloudservers/{{server_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    云服务器ID。
  --server.description
    optional    string    body    对弹性云服务器的任意描述。
    
    不能包含“<”,“>”，且长度范围为[0-85]个字符。
  --server.hostname
    optional    string    body    修改云服务hostname。
    
    命令规范：长度为 [1-64] 个字符，允许使用点号(.)分隔字符成多段，每段允许使用大小写字母、数字或连字符(-)，但不能连续使用点号(.)或连字符(-),不能以点号(.)或连字符(-)开头或结尾，不能出现（.-）和（-.）。
  --server.name
    optional    string    body    修改后的云服务器名称。
    
    只能由中文字符、英文字母、数字及“_”、“-”、“.”组成，且长度为[1-64]个字符。
  --server.security_options.secure_boot_enabled
    optional    boolean    body    是否支持安全启动 true:支持安全启动 false:不支持安全启动 默认值：false
  --server.security_options.tpm_enabled
    optional    boolean    body    是否支持vtpm启动 true:支持vtpm启动 false:不支持vtpm启动 默认值：false
  --server.user_data
    optional    string    body    修改云服务器云主机过程中待注入实例自定义数据。支持注入文本、文本文件。
    
    示例：
    
    base64编码前：
      Linux服务器：
        #!/bin/bash
        echo user_test > /home/user.txt
      Windows服务器：
        rem cmd
        echo 111 > c:\aaa.txt
    
    base64编码后：
      Linux服务器：IyEvYmluL2Jhc2gKZWNobyB1c2VyX3Rlc3QgPiAvaG9tZS91c2VyLnR4dA==
      Windows服务器：cmVtIGNtZA0KZWNobyAxMTEgJmd0OyBjOlxhYWEudHh0
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ECS UpdateServer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS UpdateServer --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "server": {
      "description": "new server test",
      "hostname": "new-server",
      "name": "string",
      "security_options": {
        "secure_boot_enabled": true,
        "tpm_enabled": true
      },
      "user_data": "IyEvYmluL2Jhc2gKZWNobyB1c2VyX3Rlc3QgPiAvaG9tZS91c2VyLnR4dA=="
    }
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ECS UpdateServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  server.tenant_id
    string    项目ID。
  server.image
    string    镜像ID。
  server.accessIPv4
    string    预留属性。
  server.accessIPv6
    string    预留属性。
  server.metadata.{*}
    string    云服务器元数据。
  server.addresses.{*}.[N].version
    integer    IP地址版本。
    
    - 4：代表IPv4。
    - 6：代表IPv6。
  server.addresses.{*}.[N].addr
    string    IP地址。
  server.created
    string    弹性云服务器创建时间。
    
    时间格式例如：2019-05-22T03:19:19Z
  server.hostId
    string    弹性云服务器所在主机的主机ID。
  server.flavor.id
    string    云服务器规格的ID。
  server.flavor.links.[N].href
    string    对应快捷链接。
  server.flavor.links.[N].rel
    string    快捷链接标记名称。
  server.OS-DCF:diskConfig
    string    扩展属性， diskConfig的类型。
    
    - MANUAL，镜像空间不会扩展。
    - AUTO，系统盘镜像空间会自动扩展为与flavor大小一致。
  server.user_id
    string    创建弹性云服务器的用户ID，格式为UUID。
  server.name
    string    弹性云服务器名称。
  server.progress
    integer    弹性云服务器进度。
  server.links.[N].href
    string    对应快捷链接。
  server.links.[N].rel
    string    快捷链接标记名称。
  server.id
    string    弹性云服务器ID，格式为UUID。
  server.updated
    string    弹性云服务器更新时间。
    
    时间格式例如：2019-05-22T03:30:52Z
  server.locked
    boolean    弹性云服务器是否为锁定状态。
    
    - true：锁定
    - false：未锁定
  server.description
    string    弹性云服务器的描述信息。
  server.tags.[N]
    array<string>    云服务器的标签列表。
    
    微版本2.26后支持，如果不使用微版本查询，响应中无tags字段。
    
    系统近期对标签功能进行了升级，升级后，返回的tag值遵循如下规则：
    
    - key与value使用“=”连接，如“key=value”。
    - 如果value为空字符串，则仅返回key。
    - key与value使用“=”连接，如“key=value”。
    - 如果value为空字符串，则仅返回key。
  server.status
    string    弹性云服务器状态。
    
    取值范围：
    
    ACTIVE、BUILD、DELETED、ERROR、HARD_REBOOT、MIGRATING、PAUSED、REBOOT、REBUILD、RESIZE、REVERT_RESIZE、SHUTOFF、SHELVED、SHELVED_OFFLOADED、SOFT_DELETED、SUSPENDED、VERIFY_RESIZE
    
    弹性云服务器状态说明请参考[云服务器状态](https://support.huaweicloud.com/api-ecs/ecs_08_0002.html)
  server.OS-EXT-SRV-ATTR:user_data
    string    创建弹性云服务器时指定的user_data（编码过后的信息）。
  server.OS-EXT-SRV-ATTR:hostname
    string    弹性云服务器的主机名。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "server": {
    "OS-DCF:diskConfig": "MANUAL",
    "accessIPv4": "",
    "accessIPv6": "",
    "addresses": {
      "01d7aef8-442b-408e-b82f-13afff51e4e4": [
        {
          "addr": "192.168.26.22",
          "version": 4
        }
      ]
    },
    "created": "2019-04-25T11:52:53Z",
    "flavor": {
      "id": "s2.large.2",
      "links": [
        {
          "href": "https://None/66c860cb130b465fbafcdee43fb09c64/flavors/s2.large.2",
          "rel": "bookmark"
        }
      ]
    },
    "hostId": "57d278e7c53d07cd34fad3ba4fdc9f3d779017d0879726d83b45a22a",
    "id": "24930df0-db4c-4a8b-8914-d0bd558564b0",
    "image": "",
    "links": [
      {
        "href": "https://None/v2/66c860cb130b465fbafcdee43fb09c64/servers/24930df0-db4c-4a8b-8914-d0bd558564b0",
        "rel": "self"
      },
      {
        "href": "https://None/66c860cb130b465fbafcdee43fb09c64/servers/24930df0-db4c-4a8b-8914-d0bd558564b0",
        "rel": "bookmark"
      }
    ],
    "metadata": {
      "virtual_env_type": "FusionCompute"
    },
    "name": "new-test-hostname0000",
    "progress": 0,
    "status": "ACTIVE",
    "tenant_id": "66c860cb130b465fbafcdee43fb09c64",
    "updated": "2019-04-28T08:15:36Z",
    "user_id": "f88581d53be64716a985c66ca28c75f6"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
