# ShowApisOverview

查询统计用户相关的总览开发指标。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/service/statistic/apis-overview`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --Dlm-Type
    optional    string    header    数据服务的版本类型，指定SHARED共享版或EXCLUSIVE专享版。
  --end_time
    required    integer    query    结束时间（13位时间戳）。
  --start_time
    required    integer    query    开始时间（13位时间戳）。
  --time_unit
    required    string    query    时间单位。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ShowApisOverview --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ShowApisOverview --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": 1,
    "start_time": 1,
    "time_unit": "value"
  }
}
```

```bash
hcloud DataArtsStudio ShowApisOverview --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  publish_num
    integer    已发布API量
  developing_num
    integer    开发中API量
  apply_num
    integer    申请量
  call_num
    integer    调用总量
  success_num
    integer    成功调用量(取数成功)
  fail_num
    integer    失败调用量(取数失败)
  legal_num
    integer    合法调用量(通过校验)
  illegal_num
    integer    非法调用量(无法通过校验)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apply_num": 4,
  "call_num": 10,
  "developing_num": 117,
  "fail_num": 1,
  "illegal_num": 0,
  "legal_num": 10,
  "publish_num": 54,
  "success_num": 9
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
