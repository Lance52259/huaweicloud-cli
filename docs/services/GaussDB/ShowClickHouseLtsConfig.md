# ShowClickHouseLtsConfig

查询实例LTS日志配置列表。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/clickhouse/instances/logs/lts-configs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --enterprise_project_id
    optional    string    query    企业项目id。
  --instance_id
    optional    string    query    ClickHouse实例ID，严格匹配UUID规则。
  --instance_name
    optional    string    query    实例名称。
  --limit
    optional    integer    query    查询记录数，默认10。不能为负数，最小值为1，最大值为100。
  --offset
    optional    integer    query    索引位置，偏移量，默认0。从第一条数据偏移offset条数据后开始查询（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

1. 执行 `hcloud GaussDB ShowClickHouseLtsConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowClickHouseLtsConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "instance_id": "value",
    "instance_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud GaussDB ShowClickHouseLtsConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_lts_configs.[N].lts_configs.[N].log_type
    string    日志类型。
  instance_lts_configs.[N].lts_configs.[N].lts_group_id
    string    LTS日志组id。
  instance_lts_configs.[N].lts_configs.[N].lts_stream_id
    string    LTS日志流id。
  instance_lts_configs.[N].lts_configs.[N].enabled
    boolean    LTS配置开关状态。
  instance_lts_configs.[N].instance.id
    string    ClickHouse实例ID。
  instance_lts_configs.[N].instance.name
    string    实例名。
  instance_lts_configs.[N].instance.mode
    string    实例主备状态。
  instance_lts_configs.[N].instance.engine_name
    string    引擎类型。
  instance_lts_configs.[N].instance.engine_version
    string    引擎版本。
  instance_lts_configs.[N].instance.status
    string    实例状态。
  instance_lts_configs.[N].instance.enterprise_project_id
    string    企业project id。
  instance_lts_configs.[N].instance.enterprise_project_name
    string    企业project名。
  total_count
    integer    实例总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_lts_configs": [
    {
      "instance": {
        "engine_name": "clickhouse",
        "engine_version": "2.0.48",
        "enterprise_project_id": "0",
        "enterprise_project_name": "string",
        "id": "4c2614fe03ae4ec28184a277b8c00c03in07",
        "mode": "Cluster",
        "name": "gauss-8c01",
        "status": "normal"
      },
      "lts_configs": [
        {
          "enabled": false,
          "log_type": "slow_log",
          "lts_group_id": "460d8437-9dcb-47d0-8c56-5758f2042272",
          "lts_stream_id": "bad1ca5d-e347-437f-be89-f2e08ce117b8"
        }
      ]
    }
  ],
  "total_count": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
