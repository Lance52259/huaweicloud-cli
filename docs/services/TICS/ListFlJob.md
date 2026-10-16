# ListFlJob

查询联邦学习作业列表

- 云服务：TICS（TICS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/leagues/{{league_id}}/fl-jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --league_id
    required    string    path    联盟id，最大32位，字母和数字组成
  --limit
    required    integer    query    每页记录数，取值0-100
  --offset
    required    integer    query    记录数偏移量
```

## 请求示例

```bash
hcloud TICS ListFlJob --cli-profile=profileName --project_id=value --league_id=value --limit=1 --offset=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "lists": [
    {
      "algorithm_type": "FIBINET",
      "create_time": "2022-10-26T09:04:50.000+00:00",
      "creator_name": "zhangsan",
      "hfl_platform_type": "LOCAL",
      "hfl_type": "TRAIN",
      "job_id": "25e5a949eb1c44528b2881448a1db5aa",
      "job_name": "ss",
      "job_type": "VFL"
    },
    {
      "algorithm_type": "LOGISTIC_REGRESSION",
      "create_time": "2022-10-19T06:45:37.000+00:00",
      "creator_name": "zhangsan",
      "description": "cc",
      "hfl_platform_type": "LOCAL",
      "hfl_type": "TRAIN",
      "job_id": "1aec7ad4ee834e3c9f08adefb7ab2fe8",
      "job_name": "featuretest",
      "job_type": "VFL"
    }
  ],
  "total": 2
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
