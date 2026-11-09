# AssociateGeipSegmentInstance

全域弹性公网IP段绑定后端实例

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/global-eip-segments/{{global_eip_segment_id}}/associate-instance`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Apig-AppCode
    required    string    header    the jwt token. get it from API-GW service
  --domain_id
    required    string    path    租户账号ID，获取租户账号ID请参见[租户账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)
  --global_eip_segment_id
    required    string    path    全域弹性公网IP段的ID
  --global_eip_segment.instance_id
    required    string    body    实例ID
  --global_eip_segment.instance_type
    required    string    body    支持绑定的实例类型
  --global_eip_segment.project_id
    required    string    body    项目ID，获取项目ID请参见[获取项目ID](https://support.huaweicloud.com/api-vpc/vpc_api_0011.html)
  --global_eip_segment.region
    required    string    body    region
  --global_eip_segment.service_id
    optional    string    body    服务id
  --global_eip_segment.service_type
    optional    string    body    服务类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GEIP AssociateGeipSegmentInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP AssociateGeipSegmentInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "global_eip_segment": {
      "instance_id": "string",
      "instance_type": "string",
      "project_id": "string",
      "region": "string",
      "service_id": "string",
      "service_type": "string"
    }
  },
  "path": {
    "domain_id": "value",
    "global_eip_segment_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GEIP AssociateGeipSegmentInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    本次请求的job id
  global_eip_segment
    string    全域弹性公网IP段信息
  global_eip_segment.id
    string    全域弹性公网IP段的ID
  global_eip_segment.name
    string    - 功能说明：全域弹性公网IP段名称
    - 取值范围：1-64，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "global_eip_segment": {
    "id": "cc3da1f6-fa84-4161-98f9-89e2563dff27",
    "name": "geip-48bb"
  },
  "job_id": "1d198de9-dded-4de1-89a6-db2ee905487e"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
