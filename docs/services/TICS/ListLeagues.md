# ListLeagues

功能描述：用户可以使用该接口获取联盟列表。

- 云服务：TICS（TICS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/league-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    每页记录数，取值0-100
  --offset
    required    integer    query    记录数偏移量
  --type
    required    string    query    查询的联盟类型，owned:创建者，participativenormal:参与者
```

## 请求示例

```bash
hcloud TICS ListLeagues --cli-profile=profileName --project_id=value --limit=1 --offset=1 --type=value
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
      "create_date": "2022-10-08T07:45:03.413+00:00",
      "create_time": 1665215103413,
      "creator_id": "098593b08f00d2a34f64c004408b64bc",
      "creator_name": "user01",
      "expire_time": 0,
      "id": "ef73b252a0ad4b5db21a12c40a413b2f",
      "league_status": "NORMAL",
      "name": "test",
      "partners": 3,
      "type": "OWNER",
      "version": "1.15.1"
    }
  ],
  "total": 1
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
