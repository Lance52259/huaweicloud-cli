# ChangeMode

该接口用于切换集群的安全模式。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/mode/change`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定修改的集群ID。
  --authority_enable
    required    boolean    body    是否开启安全模式。
    - true: 开启安全模式。
    - false: 关闭安全模式。
    默认为：true。
  --https_enable
    required    boolean    body    是否开启HTTPS。
    - true: 开启HTTPS。
    - false: 关闭HTTPS。
    默认为：true。
  --admin_pwd
    optional    string    body    安全模式下集群密码。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CSS ChangeMode/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS ChangeMode/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "admin_pwd": "string",
    "authority_enable": true,
    "https_enable": true
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CSS ChangeMode/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
