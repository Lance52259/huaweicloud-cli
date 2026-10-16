# CreateInstanceUser

创建Kafka实例的用户，用户可连接开启SASL的Kafka实例。 [ 2023年7月15日前创建的Kafka实例，一个实例最多创建20个用户。2023年7月15日及以后创建的Kafka实例，一个实例最多创建500个用户。](tag:hws,hws_hk) [一个实例最多创建500个用户。](tag:fcs,ax,hcs)

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/users`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --user_name
    required    string    body    用户名称。
    
    创建用户时，为必选参数。
  --user_passwd
    required    string    body    用户密码。
    
    创建用户时，为必选参数。
    
    密码不能和用户名相同。
    复杂度要求：
    - 输入长度为8到32位的字符串。
    - 必须包含如下四种字符中的三种组合：
      - 小写字母
      - 大写字母
      - 数字
      - 特殊字符包括（`~!@#$%^&*()-_=+\|[{}]:'",<.>/?）和空格，并且不能以-开头
  --user_desc
    optional    string    body    用户描述。
```

## 请求示例

1. 执行 `hcloud Kafka CreateInstanceUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka CreateInstanceUser --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "user_desc": "value",
    "user_name": "value",
    "user_passwd": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Kafka CreateInstanceUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
