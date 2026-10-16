# ListProgramVersionHistories

项目空间版本的操作历史

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/programs/{{program_id}}/versions/{{program_version_id}}/histories`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --program_id
    required    string    path    项目空间id
  --program_version_id
    required    string    path    项目空间版本id
  --limit
    optional    integer    query    每页数据，最大为100
  --offset
    optional    integer    query    偏移量
```

## 请求示例

1. 执行 `hcloud ProjectMan ListProgramVersionHistories --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan ListProgramVersionHistories --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "program_id": "value",
    "program_version_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud ProjectMan ListProgramVersionHistories --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  histories.[N].program_version_id
    string    版本ID
  histories.[N].operator.user_id
    string    用户uuid
  histories.[N].operator.user_name
    string    用户名
  histories.[N].operator.nick_name
    string    昵称
  histories.[N].operator.domain_id
    string    租户uuid
  histories.[N].operator.domain_name
    string    租户名
  histories.[N].operate
    string    操作类型
  histories.[N].operate_time
    string    操作时间
  histories.[N].new_value
    string    操作后的值
  histories.[N].old_value
    string    操作前的值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "histories": [
    {
      "new_value": "平子",
      "old_value": "平子",
      "operate": "新建",
      "operate_time": "平子",
      "operator": {
        "domain_id": "9b33eb1d219140fea54d3b5ac689b073",
        "domain_name": "devcloud_test",
        "nick_name": "红海",
        "user_id": "0a938608ac00f2271f2ec01cccb94c19",
        "user_name": "Banna"
      },
      "program_version_id": 123454
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "参数错误"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
