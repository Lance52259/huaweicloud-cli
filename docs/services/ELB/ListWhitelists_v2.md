# ListWhitelists

查询白名单，支持过滤查询和分页查询。

- 云服务：ELB（ELB）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/elb/whitelists`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enable_whitelist
    optional    boolean    query    是否开启访问控制开关。true：打开false：关闭
  --id
    optional    string    query    白名单ID。
  --limit
    optional    integer    query    分页查询中每页的白名单个数
  --listener_id
    optional    string    query    白名单关联的监听器ID。
  --marker
    optional    string    query    分页查询的起始的资源id，表示上一页最后一条查询记录的白名单的id。不指定时表示查询第一页。
  --page_reverse
    optional    boolean    query    分页的顺序，true表示从后往前分页，false表示从前往后分页，默认为false。
  --whitelist
    optional    string    query    白名单IP的字符串。
```

## 请求示例

1. 执行 `hcloud ELB ListWhitelists/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB ListWhitelists/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enable_whitelist": true,
    "id": "value",
    "limit": 1,
    "listener_id": "value",
    "marker": "value",
    "page_reverse": true,
    "whitelist": "value"
  }
}
```

```bash
hcloud ELB ListWhitelists/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  whitelists.[N].id
    string    白名单id
  whitelists.[N].tenant_id
    string    白名单所在的项目ID
  whitelists.[N].listener_id
    string    白名单关联的监听器ID
  whitelists.[N].enable_whitelist
    boolean    是否开启白名单访问控制开关。true：开启；false：关闭
  whitelists.[N].whitelist
    string    白名单IP列表。可以是ip，例如192.168.10.123；也可以是一个网段，例如192.168.10.1/24；不同的值之间用逗号分隔
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "whitelists": [
    {
      "enable_whitelist": true,
      "id": "eabfefa3fd1740a88a47ad98e132d238",
      "listener_id": "eabfefa3fd1740a88a47ad98e132d238",
      "tenant_id": "eabfefa3fd1740a88a47ad98e132d238",
      "whitelist": "192.168.11.1,192.168.0.1/24,192.168.201.18/8,100.164.0.1/24"
    },
    {
      "enable_whitelist": true,
      "id": "eabfefa3fd1740a88a47ad98e132d326",
      "listener_id": "eabfefa3fd1740a88a47ad98e132d327",
      "tenant_id": "eabfefa3fd1740a88a47ad98e132d436",
      "whitelist": "192.168.12.1,192.168.1.1/24,192.168.203.18/8,100.164.5.1/24"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
