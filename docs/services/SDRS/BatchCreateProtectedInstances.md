# BatchCreateProtectedInstances

典型场景：没有特殊操作场景
接口功能：批量创建保护实例。保护实例创建完成后，系统默认容灾站点云服务器名称与生产站点云服务器名称相同，但ID不同。

- 云服务：SDRS（SDRS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/protected-instances/batch`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --protected_instances.name_prefix
    required    string    body    保护实例的名称前缀，批量创建保护实例时，为区分不同保护实例，创建过程中系统会自动在名称后加"-0001"的类似标记，故此时名称的长度为[1-59]个字符。只包含中文字符、英文字母（a～ｚ、Ａ～Ｚ）、数字（０~９）、小数点（．）、下划线（_）、中划线（-）。
  --protected_instances.server_group_id
    required    string    body    需要加入的保护组ID。
  --protected_instances.servers.[N].server_id
    required    string    body    指定的生产站点云服务器ID。
  --protected_instances.cluster_id
    optional    string    body    专属分布式存储池ID。当容灾站点磁盘选择专属分布式存储时指定该字段。
  --protected_instances.dedicated_host_id
    optional    string    body    专属主机id，此属性仅在tenancy值为dedicated时有效。若不指定此属性，系统将自动分配租户可以自动放置弹性云服务器的专属主机。
  --protected_instances.description
    optional    string    body    保护实例的描述，最大支持长度为64个字符。不能包含左尖括号（<）或右尖括号（>）。
  --protected_instances.primary_subnet_id
    optional    string    body    容灾站点云服务器主网卡所在的子网subnetID，与neutron_network_id字段值一致。
  --protected_instances.servers.[N].flavorRef
    optional    string    body    指定的容灾站点云服务器的flavor ID。
  --protected_instances.tags.[N].key
    optional    string    body    键。同一资源的key值不能重复。最大长度为36个UNICODE字符。key不能为空，不允许为空字符串。不能包含以下字符：非打印字符ASCII(0-31)特殊字符“*”,“<”,“>”,“\”,“=”,“,”,“|”,“/”键。不能为空。对于同一资源键值唯一。
  --protected_instances.tags.[N].value
    optional    string    body    值。最大长度为43个UNICODE字符。value不能为空，可以为空字符串。不能包含以下字符：非打印字符ASCII(0-31)特殊字符“*”,“<”,“>”,“\”,“=”,“,”,“|”,“/”。长度不超过43个字符。
  --protected_instances.tenancy
    optional    string    body    在专属主机或共享池中创建容灾站点云服务器，默认为在共享池中创建。值为：shared或dedicated。shared：表示共享池。dedicated：表示专属主机。
```

## 请求示例

1. 执行 `hcloud SDRS BatchCreateProtectedInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SDRS BatchCreateProtectedInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "protected_instances": {
      "cluster_id": "value",
      "dedicated_host_id": "value",
      "description": "value",
      "name_prefix": "value",
      "primary_subnet_id": "value",
      "server_group_id": "value",
      "servers": [
        {
          "flavorRef": "value",
          "server_id": "value"
        }
      ],
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ],
      "tenancy": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud SDRS BatchCreateProtectedInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    成功返回jobId信息
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "0000000062db92d70162db9d200f00bb"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "code": "SDRS.1305",
    "message": "Server already used to create a protected instance"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
