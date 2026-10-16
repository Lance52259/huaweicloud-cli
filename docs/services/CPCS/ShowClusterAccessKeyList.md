# ShowClusterAccessKeyList

查询密码服务集群已授权的访问密钥列表

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dew/cpcs/cluster/{{cluster_id}}/access-keys`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    密码集群ID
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
```

## 请求示例

1. 执行 `hcloud CPCS ShowClusterAccessKeyList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPCS ShowClusterAccessKeyList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "app_name": "value",
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud CPCS ShowClusterAccessKeyList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].access_key_id
    string    访问密钥ID
  result.[N].status
    string    访问密钥状态
  result.[N].app_name
    string    访问密钥所属的应用名称
  result.[N].access_key
    string    访问密钥AK
  result.[N].key_name
    string    访问密钥名称
  result.[N].create_time
    integer    应用的创建时间，UNIX时间戳，单位毫秒
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "access_key": "string",
      "access_key_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe",
      "app_name": "test_app",
      "create_time": 1702181694618,
      "key_name": "test",
      "status": "enable"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
