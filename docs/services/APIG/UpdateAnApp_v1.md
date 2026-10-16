# UpdateAnApp

修改指定APP的信息。其中可修改的属性为：name、remark，当支持用户自定义key和secret的开关开启时，app_key和app_secret也支持修改，其它属性不可修改。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`PUT /v1.0/apigw/apps/{{app_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --app_id
    required    string    path    APP的编号
  --name
    required    string    body    APP的名称。支持汉字，英文，数字，下划线，且只能以英文和汉字开头，3 ~ 64个字符。
    > 中文字符必须为UTF-8或者unicode编码。
  --app_key
    optional    string    body    APP的key。支持英文，数字，“_”,“-”,且只能以英文或数字开头，8 ~ 64个字符。
    > 只支持部分region。
  --app_secret
    optional    string    body    密钥。支持英文，数字，“_”,“-”,“_”,“!”,“@”,“#”,“$”,“%”且只能以英文或数字开头，8 ~ 64个字符。
    > 只支持部分region。
  --remark
    optional    string    body    APP描述。字符长度不能大于255。
    > 中文字符必须为UTF-8或者unicode编码。
```

## 请求示例

1. 执行 `hcloud APIG UpdateAnApp/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG UpdateAnApp/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "app_key": "value",
    "app_secret": "value",
    "name": "value",
    "remark": "value"
  },
  "path": {
    "app_id": "value"
  }
}
```

```bash
hcloud APIG UpdateAnApp/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
