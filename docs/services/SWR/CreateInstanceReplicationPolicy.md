# CreateInstanceReplicationPolicy

创建镜像同步策略

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/replication/policies`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    企业仓库实例ID
  --enabled
    required    boolean    body    是否启用，默认为false
  --filters.[N].type
    required    string    body    过滤类型，可选name，tag
  --filters.[N].value
    required    string    body    过滤类型对应的正则表达式(type为name时，对应的是命名空间及制品仓库，例如library/**； type为tag时，对应的是制品版本，例如：**repo和**tag； 正则表达式有多个时，用英文逗号分隔，且在最外层加{}，如library/{test,test*,*test})
  --name
    required    string    body    策略名称, 1-256字符组成，只能包含英文大小写、数字、汉字、中划线和下划线。
  --repo_scope_mode
    required    string    body    repo的选择方式，regular，selection
  --trigger.type
    required    string    body    触发类型，老化规则只支持manual(手动)、scheduled(定时+手动)；同步策略支持manual(手动)、scheduled(定时+手动)、event_based(事件触发+手动);镜像签名支持manual(手动)、event_based(事件触发+手动)
  --description
    optional    string    body    策略描述
  --dest_namespace
    optional    string    body    目标命名空间名，默认值为空值
  --dest_namespace_replace_count
    optional    integer    body    在镜像复制过程中，针对多路径镜像名称，可通过设置替换层级来优化仓库目录结构。支持的值为-1,0,1,2,3。dest_namespace_replace_count不传值，则默认为-1。假设原始镜像路径为 a/b/c/d/img，其中a为原始镜像的命名空间名称，目标命名空间为 ns，不同替换级别的效果如下：
    -1：替换所有级：'a/b/c/d/img' -> 'ns/img'
    0：无替换：'a/b/c/d/img' -> 'ns/a/b/c/d/img'
    1：替换1级：'a/b/c/d/img' -> 'ns/b/c/d/img'
    2：替换2级：'a/b/c/d/img' -> 'ns/c/d/img'
    3：替换3级：'a/b/c/d/img' -> 'ns/d/img'
  --dest_registry.id
    optional    integer    body    The registry ID.
  --override
    optional    boolean    body    是否覆盖，默认为false
  --src_registry.id
    optional    integer    body    The registry ID.
  --trigger.trigger_settings.cron
    optional    string    body    定时设置，cron格式描述 '* * * * * *'。cron 基于 UTC 时间。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SWR CreateInstanceReplicationPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR CreateInstanceReplicationPolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "dest_namespace": "string",
    "dest_namespace_replace_count": 0,
    "dest_registry": {
      "id": 0
    },
    "enabled": true,
    "filters": [
      {
        "type": "string",
        "value": "string"
      }
    ],
    "name": "string",
    "override": true,
    "repo_scope_mode": "string",
    "src_registry": {
      "id": 0
    },
    "trigger": {
      "trigger_settings": {
        "cron": "string"
      },
      "type": "manual"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SWR CreateInstanceReplicationPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    integer    命名空间ID
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "id": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
