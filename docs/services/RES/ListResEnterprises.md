# ListResEnterprises

查询用户在当前项目id下的企业项目列表。在创建工作空间时需要提供企业项目id。

- 云服务：RES（RES）
- 接口版本：v1
- 请求方式：`GET /v2.0/{{project_id}}/enterprise-projects`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud RES ListResEnterprises --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enterprise_projects.[N].created_at
    string    创建时间。
  enterprise_projects.[N].description
    string    描述。
  enterprise_projects.[N].id
    string    企业项目id。
  enterprise_projects.[N].name
    string    企业项目名称。
  enterprise_projects.[N].status
    integer    状态。
  enterprise_projects.[N].updated_at
    string    更新时间。
  is_success
    boolean    是否成功。
  message
    string    返回消息（请求成功时，不返回此字段）。
  error_code
    string    错误码（请求成功时，不返回此字段）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enterprise_projects": [
    {
      "id": "0",
      "name": "default",
      "status": 1
    },
    {
      "created_at": "2019-12-12T06:41:26Z",
      "description": "res-developer-test",
      "id": "f785ffdf13bd-4e6cbdf614f2d5ec7f78",
      "name": "res-developer",
      "status": 1,
      "updated_at": "2019-12-12T06:41:26Z"
    },
    {
      "created_at": "2019-12-10T01:51:08Z",
      "id": "5d1c5366e616426a88b70f80c1873f18",
      "name": "w1",
      "status": 1,
      "updated_at": "2019-12-10T01:51:08Z"
    },
    {
      "created_at": "2019-09-25T07:07:11Z",
      "id": "a82d585fdb934850aedc06e4e534f1b8",
      "name": "project1",
      "status": 1,
      "updated_at": "2019-09-25T07:07:11Z"
    }
  ],
  "is_success": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
