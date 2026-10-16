# UpdateNa

创建&更新北向NA信息

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/nas/{{na_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --na_id
    required    string    path    北向数据接收端点ID
  --access_type
    required    string    body    接入类型
  --endpoint
    required    string    body    访问URL地址
  --name
    required    string    body    NA系统名称
  --access_roma_info.app_key
    optional    string    body    认证key，加密存储
  --access_roma_info.app_secret
    optional    string    body    认证secret，加密存储
  --auth_aksk_info.secret
    optional    string    body    鉴权密钥
  --auth_type
    optional    string    body    鉴权方式
  --description
    optional    string    body    北向NA系统描述
```

## 请求示例

1. 执行 `hcloud IoTEdge UpdateNa/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge UpdateNa/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "access_roma_info": {
      "app_key": "value",
      "app_secret": "value"
    },
    "access_type": "value",
    "auth_aksk_info": {
      "secret": "value"
    },
    "auth_type": "value",
    "description": "value",
    "endpoint": "value",
    "name": "value"
  },
  "path": {
    "na_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IoTEdge UpdateNa/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  na_id
    string    NA系统ID，提供给其他系统访问的唯一标识
  name
    string    NA系统名称
  description
    string    北向NA系统描述
  endpoint
    string    访问URL地址
  auth_type
    string    鉴权方式
  access_type
    string    接入类型
  access_roma_info.app_key
    string    认证key，加密存储
  create_time
    string    创建时间
  update_time
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_roma_info": {
    "app_key": "ebf59208-4c6b-4b06-9b69-494e9df475a3"
  },
  "access_type": "ROMA",
  "auth_type": "AKSK",
  "create_time": "2020-05-28T11:31:29.740Z",
  "description": "这是一个北向NA",
  "endpoint": "https://068b72f3b75444dda67cc6e2286a4c20.apic.cn-south-1.huaweicloudapis.com",
  "na_id": "na_id_1",
  "name": "北向系统1",
  "update_time": "2020-05-28T11:31:29.740Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
