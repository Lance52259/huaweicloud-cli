# CreateProtectedInstance

创建保护实例。保护实例创建完成后，系统默认容灾站点云服务器名称与生产站点云服务器名称相同，但ID不同。如果需要修改云服务器名称，请在保护实例详情页面单击云服务器名称，进入云服务器详情页面进行修改

- 云服务：SDRS（SDRS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/protected-instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --protected_instance.name
    required    string    body    指定保护实例的名称，最大支持长度为64个字节。只包含中文字符、英文字母（a～ｚ、Ａ～Ｚ）、数字（０~９）、小数点（．）、下划线（_）、中划线（-）。
  --protected_instance.server_group_id
    required    string    body    需要加入的保护组ID。
  --protected_instance.server_id
    required    string    body    指定的生产站点云服务器ID。
  --protected_instance.cluster_id
    optional    string    body    专属分布式存储池ID。
    当容灾站点磁盘选择专属分布式存储时指定该字段。
  --protected_instance.dedicated_host_id
    optional    string    body    专属主机id，此属性仅在tenancy值为dedicated时有效。
    若不指定此属性，系统将自动分配租户可以自动放置弹性云服务器的专属主机。
  --protected_instance.description
    optional    string    body    指定保护实例的描述，最大支持长度为64个字节。不能包含左尖括号（<）或右尖括号（>）。
  --protected_instance.flavorRef
    optional    string    body    指定的容灾站点云服务器的flavor ID。
    查询flavor列表，请参见查询云服务器规格变更支持列表。
     说明:不指定此参数时，容灾站点云服务器的flavor ID默认和生产站点云服务器保持一致。
    不同规格的云服务器在性能上存在差异，可能会对云服务器上运行的应用产生影响。为保证切换/故障切换后云服务器的性能，建议容灾站点服务器的规格（CPU、内存）不低于生产站点云服务器的规格（CPU、内存）。
    生产站点云服务器和容灾站点云服务器的flavor存在匹配关系，可以通过上述接口使用生产站点云服务器过滤出满足要求的容灾站点云服务器flavor。
  --protected_instance.primary_ip_address
    optional    string    body    容灾站点云服务器主网卡IP地址。此参数仅在传入primary_subnet_id时有效。指定primary_subnet_id时，如果不指定该参数，将自动分配容灾站点云服务器主网卡IP地址。
  --protected_instance.primary_subnet_id
    optional    string    body    容灾站点云服务器主网卡所在的子网subnetID，与neutron_network_id字段值一致。
  --protected_instance.tags.[N].key
    optional    string    body    键。同一资源的key值不能重复。最大长度为36个UNICODE字符。key不能为空，不允许为空字符串。不能包含以下字符：非打印字符ASCII(0-31)特殊字符“*”,“<”,“>”,“\”,“=”,“,”,“|”,“/”键。不能为空。对于同一资源键值唯一。
  --protected_instance.tags.[N].value
    optional    string    body    值。最大长度为43个UNICODE字符。value不能为空，可以为空字符串。不能包含以下字符：非打印字符ASCII(0-31)特殊字符“*”,“<”,“>”,“\”,“=”,“,”,“|”,“/”。长度不超过43个字符。
  --protected_instance.tenancy
    optional    string    body    在专属主机或共享池中创建容灾站点云服务器，默认为在共享池中创建。
    值为：shared或dedicated。shared：表示共享池。
    dedicated：表示专属主机。
```

## 请求示例

1. 执行 `hcloud SDRS CreateProtectedInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SDRS CreateProtectedInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "protected_instance": {
      "cluster_id": "value",
      "dedicated_host_id": "value",
      "description": "value",
      "flavorRef": "value",
      "name": "value",
      "primary_ip_address": "value",
      "primary_subnet_id": "value",
      "server_group_id": "value",
      "server_id": "value",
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
hcloud SDRS CreateProtectedInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    成功返回jobId信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "0000000062db92d70162db9d200f00bb"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
