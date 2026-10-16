# ShowAppList

查询应用列表

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dew/cpcs/apps`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_name
    optional    string    query    应用名称
  --limit
    optional    integer    query    指定查询返回记录条数，默认值10
  --offset
    optional    integer    query    索引位置，从offset指定的下一条数据开始查询默认值为0
  --sort_dir
    optional    string    query    排序方向，支持以下值：
    - **DESC** : 降序（默认）
    - **ASC** : 升序
  --sort_key
    optional    string    query    排序属性，目前支持以下属性：
    - **create_time** : 应用的创建时间（默认）
  --vpc_name
    optional    string    query    所属的VPC名称
```

## 请求示例

1. 执行 `hcloud CPCS ShowAppList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPCS ShowAppList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_name": "value",
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "vpc_name": "value"
  }
}
```

```bash
hcloud CPCS ShowAppList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    满足条件的应用总数
  result.[N].app_id
    string    应用ID
  result.[N].app_name
    string    应用名称
  result.[N].vpc_id
    string    应用所属的VPC的ID
  result.[N].vpc_name
    string    应用所属的VPC的名称
  result.[N].subnet_id
    string    应用所属的VPC的子网iID
  result.[N].subnet_name
    string    应用所属的VPC的子网
  result.[N].domain_id
    string    账号ID
  result.[N].description
    string    应用描述
  result.[N].create_time
    integer    应用的创建时间，UNIX时间戳，单位毫秒
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "app_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe",
      "app_name": "test",
      "create_time": "1702181694618",
      "description": "财务系统",
      "domain_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe",
      "subnet_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe",
      "subnet_name": "subnet-bc37(192.168.0.0/24)",
      "vpc_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe",
      "vpc_name": "vpc-test"
    },
    {
      "app_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcc4",
      "app_name": "test1",
      "create_time": "1702181694618",
      "description": "IT系统",
      "domain_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe",
      "subnet_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe",
      "subnet_name": "subnet-bc28(192.168.0.0/24)",
      "vpc_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe",
      "vpc_name": "vpc-test1"
    }
  ],
  "total_num": 20
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
