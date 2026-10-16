# ListSqlJob

查询联邦分析作业列表

- 云服务：TICS（TICS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/leagues/{{league_id}}/sql-jobs`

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
hcloud TICS ListSqlJob --cli-profile=profileName --project_id=value --league_id=value --limit=1 --offset=1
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
      "approval_status": "NEW",
      "create_time": "2022-10-10T08:05:41.000+00:00",
      "creator_id": "09c680046180d4f91f41c0043e77e0e8",
      "creator_name": "zhangyafei",
      "deleted": false,
      "description": "",
      "domain_id": "098593b06a80d2a30f5fc004c28f6da0",
      "id": "81b5641f6f14452aa251c5389433d0d9",
      "job_type": "SQL",
      "league_id": "ef73b252a0ad4b5db21a12c40a413b2f",
      "name": "内存不足作业",
      "update_time": "2022-10-13T06:35:20.000+00:00",
      "update_user_id": "09c680046180d4f91f41c0043e77e0e8",
      "update_user_name": "zhangyafei"
    },
    {
      "approval_status": "NEW",
      "create_time": "2022-10-08T09:37:25.000+00:00",
      "creator_id": "09c680046180d4f91f41c0043e77e0e8",
      "creator_name": "zhangyafei",
      "deleted": false,
      "description": "",
      "domain_id": "098593b06a80d2a30f5fc004c28f6da0",
      "id": "ccb1d77a6ca140248d74fce2ceb3679d",
      "job_type": "SQL",
      "league_id": "ef73b252a0ad4b5db21a12c40a413b2f",
      "name": "sql1",
      "update_time": "2022-10-09T08:02:39.000+00:00",
      "update_user_id": "09c680046180d4f91f41c0043e77e0e8",
      "update_user_name": "zhangyafei"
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
