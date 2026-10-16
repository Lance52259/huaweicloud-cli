# ListSummary

查询转码概览信息，（仅供控制台调用）。
转码控制台有个概览页面，用于展示登录租户最近一个月或最近一周转码时长（分钟）、转码任务数量。仅展示转码成功的，按结束时间算。


- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/transcodings/summary`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project_Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息, 与路径参数中的项目ID相同。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --range
    required    string    query    查询范围
```

## 请求示例

```bash
hcloud MPC ListSummary --cli-profile=profileName --project_id=value --range=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  summary.[N].duration
    number    转码源文件时长，单位：分钟，精确到小数点后两位。
  summary.[N].task_count
    integer    任务数
  summary.[N].date
    string    日期,格式样例：2018/03/01.
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "summary": [
    {
      "date": "string",
      "duration": 0,
      "task_count": 0
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
