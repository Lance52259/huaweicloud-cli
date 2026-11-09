# AddSite

新增站点信息的接口。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/sites`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --site_configs.[N].access_config.access_mode
    required    string    body    接入方式。
    - INTERNET：表示Internet接入。
    - DEDICATED：表示专线接入。
    - BOTH：表示两种接入方式都支持。
  --site_configs.[N].access_config.dedicated_cidrs
    optional    string    body    专线接入网段列表，多个网段信息用分号隔开，列表长度不超过5。
  --site_configs.[N].availability_zone
    optional    string    body    开通服务资源使用的可用分区。
  --site_configs.[N].network_config.subnet_ids.[N]
    optional    array<string>    body    指定业务子网的网络id。
  --site_configs.[N].network_config.vpc_id
    optional    string    body    VPC ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace AddSite --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace AddSite --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "site_configs": [
      {
        "access_config": {
          "access_mode": "INTERNET",
          "dedicated_cidrs": "192.168.0.0/24;10.0.0.0/16"
        },
        "availability_zone": "string",
        "network_config": {
          "subnet_ids": [
            {}
          ],
          "vpc_id": "string"
        }
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace AddSite --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    初始化站点的任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "040504q59-3527-4bw4-955b-c586fw22e11q633"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
