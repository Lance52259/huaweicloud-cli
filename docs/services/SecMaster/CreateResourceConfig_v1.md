# CreateResourceConfig

创建云日志资源

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/cloud-logs/resource`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --domain_id
    required    string    body    租户ID
  --resources.[N].enable
    required    string    body    是否使能： active, inactive
  --resources.[N].region_id
    required    string    body    区域ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster CreateResourceConfig/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateResourceConfig/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "domain_id": "ac7438b990ef4a37b741004eb45e8bf4",
    "resources": [
      {
        "enable": "active",
        "region_id": "cn-southwest-2"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster CreateResourceConfig/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  datasets.[N].alert
    boolean    是否触发告警
  datasets.[N].allow_alert
    boolean    是否允许告警
  datasets.[N].allow_lts
    boolean    是否允许长期存储
  datasets.[N].create_time
    integer    创建时间，单位为毫秒的时间戳
  datasets.[N].domain_id
    string    租户ID，唯一标识
  datasets.[N].enable
    string    启用状态，例如 "active" 表示启用
  datasets.[N].project_id
    string    项目ID，唯一标识
  datasets.[N].region
    boolean    是否是区域级数据
  datasets.[N].region_id
    string    区域ID，表示当前区域
  datasets.[N].success
    boolean    操作是否成功
  datasets.[N].total
    integer    总记录数
  datasets.[N].update_time
    integer    更新时间，单位为毫秒的时间戳
  datasets.[N].workspace_id
    string    工作空间ID，唯一标识
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
