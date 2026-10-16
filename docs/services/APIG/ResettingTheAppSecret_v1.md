# ResettingTheAppSecret

重置指定APP的密钥。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`PUT /v1.0/apigw/apps/secret/{{app_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --app_id
    required    string    path    APP的编号，可通过查询APP列表获取
  --app_secret
    required    string    body    密钥支持英文，数字，“_”,“-”,“_”,“!”,“@”,“#”,“$”,“%”,且只能以英文或数字开头，8 ~ 64个字符。用户自定义APP的密钥需要开启配额开关
```

## 请求示例

```bash
hcloud APIG ResettingTheAppSecret/v1 --cli-profile=profileName --app_id=value --app_secret=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  creator
    string    APP的创建者
    - USER：用户自行创建
    - MARKET：云商店分配
  update_time
    string    更新时间
  app_key
    string    APP的key
  name
    string    名称
  remark
    string    描述
  id
    string    编号
  app_secret
    string    密钥
  register_time
    string    注册时间
  status
    integer    状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_key": "d49b1cbf-cc81-4a5f-b2a0-61b568e376eb",
  "app_secret": "******",
  "creator": "USER",
  "id": "14b399ac-967f-4115-bb62-c0346b4537e9",
  "name": "app_001",
  "register_time": "2017-12-28T12:26:54.2345858Z",
  "remark": "第一个应用",
  "status": 1,
  "update_time": "2017-12-28T12:26:54.2345858Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
