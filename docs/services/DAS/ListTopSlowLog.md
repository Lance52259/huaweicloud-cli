# ListTopSlowLog

查询TOP慢SQL列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/top-slow-log`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --end_at
    required    integer    query    结束时间
  --num
    required    integer    query    TOP数量
  --start_at
    required    integer    query    开始时间
```

## 请求示例

1. 执行 `hcloud DAS ListTopSlowLog --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListTopSlowLog --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_at": 1,
    "num": 1,
    "start_at": 1
  }
}
```

```bash
hcloud DAS ListTopSlowLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  top_slow_log_list.[N].instance_id
    string    实例ID
  top_slow_log_list.[N].instance_name
    string    实例数量
  top_slow_log_list.[N].slow_log_num
    integer    慢SQL数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "top_slow_log_list": [
    {
      "instance_id": "5c59fa7d6f09456b947f32922f9aeda1in01",
      "instance_name": "DAS-MYSQL-AT",
      "slow_log_num": 21
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
