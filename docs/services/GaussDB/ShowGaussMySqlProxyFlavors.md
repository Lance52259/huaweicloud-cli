# ShowGaussMySqlProxyFlavors

查询数据库代理规格信息。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/proxy/flavors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    实例ID。
  --proxy_id
    optional    string    query    数据代理的ID, 规格变更场景需要传该参数，过滤掉无法变更的目标规格
  --query_type
    optional    string    query    查询的场景
```

## 请求示例

1. 执行 `hcloud GaussDB ShowGaussMySqlProxyFlavors --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowGaussMySqlProxyFlavors --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "proxy_id": "value",
    "query_type": "value"
  }
}
```

```bash
hcloud GaussDB ShowGaussMySqlProxyFlavors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  proxy_flavor_groups.[N].group_type
    string    规格组类型，如x86、arm。
  proxy_flavor_groups.[N].proxy_flavors.[N].vcpus
    string    CPU大小。例如：1表示1U。
  proxy_flavor_groups.[N].proxy_flavors.[N].ram
    string    内存大小，单位为GB。
  proxy_flavor_groups.[N].proxy_flavors.[N].db_type
    string    数据库类型。
  proxy_flavor_groups.[N].proxy_flavors.[N].id
    string    Proxy规格ID。
  proxy_flavor_groups.[N].proxy_flavors.[N].spec_code
    string    Proxy规格码。
  proxy_flavor_groups.[N].proxy_flavors.[N].az_status
    object    其中key是可用区编号，value是规格所在az的状态。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "proxy_flavor_groups": {
    "group_type": "X86",
    "proxy_flavors": {
      "az_status": {
        "az1": "normal"
      },
      "db_type": "Proxy",
      "id": "19be4c5d-d363-3342-bdbc-0dd9dbf7fafe",
      "ram": 4,
      "spec_code": "gaussdb.proxy.large.x86.2",
      "vcpus": 2
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
