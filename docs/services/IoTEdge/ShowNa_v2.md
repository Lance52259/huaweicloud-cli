# ShowNa

查询北向NA信息详情

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/nas/{{na_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --na_id
    required    string    path    北向数据接收端点ID
```

## 请求示例

```bash
hcloud IoTEdge ShowNa/v2 --cli-profile=profileName --project_id=value --na_id=value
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
  "description": "这是一个北向NA",
  "endpoint": "https://068b72f3b75444dda67cc6e2286a4c20.apic.cn-south-1.huaweicloudapis.com",
  "na_id": "na_id",
  "name": "北向系统1"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
