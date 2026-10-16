# ListAvailableZone

查询规格未售罄的可用区

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/available-zone`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --db_use_type
    required    string    body    迁移场景
    migration实时迁移，sync实时同步，dataGuard实时灾备，subscription实时订阅，replay流量回放
  --engine_type
    required    string    body    引擎类型
  --job_direction
    required    string    body    迁移方向，up ：入云 ，灾备场景时对应本云为备，down：出云，灾备场景时对应本云为主，non-dbs：自建
  --node_type
    required    string    body    规格类型。
    micro：极小，small：小，medium：中，high：高，xlarge：超高，2xlarge：极高
  --multi_write
    optional    string    body    是否是双主灾备，不填默认为false
```

## 请求示例

1. 执行 `hcloud DRS ListAvailableZone/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ListAvailableZone/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "db_use_type": "value",
    "engine_type": "value",
    "job_direction": "value",
    "multi_write": "value",
    "node_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DRS ListAvailableZone/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  az_infos.[N].code
    string    可用区标识代码
  az_infos.[N].name
    string    可用区名称
  az_infos.[N].status
    string    可用区状态，ENABLED：可用，DISABLED：不可用
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "az_infos": [
    {
      "code": "az1xahz",
      "name": "az1xahz",
      "status": "DISABLED"
    },
    {
      "code": "az2xahz",
      "name": "az2",
      "status": "ENABLED"
    },
    {
      "code": "az3xahz",
      "name": "az3",
      "status": "ENABLED"
    },
    {
      "code": "az4xahz",
      "name": "az4",
      "status": "ENABLED"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
