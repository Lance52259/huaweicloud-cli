# CreateUser

创建用户

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/users`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    用户名，长度5~31之间，首位不能为数字，特殊字符只能包含下划线“_”、中划线“-”和空格
  --password
    required    string    body    用户密码，在8-32位之间支持用户自定义密码长度，至少包含以下四种字符中的两种： 大写字母、小写字母、数字和特殊字符。
  --role
    required    string    body    角色类型：管理员(ADMIN)、操作者(OPERATOR)
  --areacode
    optional    string    body    国家码。中国大陆为“0086”
  --email
    optional    string    body    用户邮箱，需符合邮箱格式
  --phone
    optional    string    body    用户手机号，纯数字，长度小于等于32位。必须与国家码同时存在。
  --settings.cpu_quota
    optional    integer    body    作业的CPU资源配额，单位核
  --settings.job_quota
    optional    integer    body    允许同时运行的作业数
  --settings.job_timeout
    optional    integer    body    作业执行超时时长，单位天
  --settings.mem_quota
    optional    integer    body    作业的内存资源配额，单位GB
  --settings.projects_per_user
    optional    integer    body    用户可创建项目数配额
```

## 请求示例

1. 执行 `hcloud eiHealth CreateUser/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth CreateUser/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "areacode": "value",
    "email": "value",
    "name": "value",
    "password": "value",
    "phone": "value",
    "role": "value",
    "settings": {
      "cpu_quota": 1,
      "job_quota": 1,
      "job_timeout": 1,
      "mem_quota": 1,
      "projects_per_user": 1
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud eiHealth CreateUser/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    用户id
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "id": "7116d09f88fa41908676fdd4b039..."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
