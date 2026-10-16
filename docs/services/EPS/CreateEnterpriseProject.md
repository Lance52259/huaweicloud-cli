# CreateEnterpriseProject

创建企业项目。

- 云服务：EPS（EPS）
- 接口版本：v1
- 请求方式：`POST /v1.0/enterprise-projects`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --name
    required    string    body    只能由中文字符、英文字母（a~zA~Z）、数字（0~9）、下划线（_）、中划线（-）组成，且长度为[1-64]个字符。名称不能为大小写混合的default，且在租户账号内唯一。
  --description
    optional    string    body    最大长度512个字符。
  --type
    optional    string    body    企业项目类型
```

## 请求示例

```bash
hcloud EPS CreateEnterpriseProject --cli-profile=profileName --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  enterprise_project.id
    string    企业项目ID
  enterprise_project.name
    string    企业项目名称
  enterprise_project.description
    string    企业项目描述
  enterprise_project.status
    integer    企业项目状态。1启用，2停用
  enterprise_project.created_at
    string    创建时间，格式为UTC格式。如：2018-05-18T06:49:06Z。
  enterprise_project.updated_at
    string    修改时间，格式为UTC格式。如：2018-05-28T02:21:36Z。
  enterprise_project.type
    string    项目类型：
    - prod：商用项目
    - poc：测试项目
  enterprise_project.delete_flag
    boolean    删除标识，false-未删除；true-已删除
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "enterprise_project": {
    "created_at": "2016-03-28T00:00:00Z",
    "description": "描述",
    "id": "5aa119a8-d25b-45a7-8d1b-88e127885635",
    "name": "enterprise_project1",
    "status": 1,
    "type": "prod",
    "updated_at": "2016-03-28T00:00:00Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
