# ShowPool

获取单个专属存储池详情。

- 云服务：DSS（DSS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/pools/{{dss_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dss_id
    required    string    path    专属分布式存储池ID。
  --usage
    optional    boolean    query    当usage=true时，返回值带有专属分布式存储池容量信息，默认为false。
```

## 请求示例

```bash
hcloud DSS ShowPool --cli-profile=profileName --project_id=value --dss_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    专属分布式存储池名称。
  id
    string    专属分布式存储池ID。
  project_id
    string    所属的项目ID。
  capacity
    integer    申请的专属分布式存储池容量，单位GB。
  type
    string    专属分布式存储池的存储类型。
    
    SAS：高IO专属分布式存储池。
    SSD：超高IO专属分布式存储池。
  status
    string    专属分布式存储池的状态，详细信息请参考"[专属分布式存储池状态](https://support.huaweicloud.com/api-dss/dss_02_0023.html)"。
  availability_zone
    string    专属分布式存储池所在AZ。
  created_at
    string    创建时间。
  total_capacity_gb
    integer    总容量。
  used_capacity_gb
    integer    已使用容量。
  provisioned_capacity_gb
    integer    已分配容量。
  max_over_subscription_ratio
    number    超分比。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "availability_zone": "AZ1",
  "capacity": 100,
  "created_at": "2022-12-18T15:57:56.299000",
  "id": "c950ee97-587c-4f24-8a74-3367e3da570f",
  "max_over_subscription_ratio": 1,
  "name": "dedicatedStorage01",
  "project_id": "63d910f2705a487ebe4e1c274748d9e1",
  "provisioned_capacity_gb": 700,
  "status": "available",
  "total_capacity_gb": 1000,
  "type": "SSD",
  "used_capacity_gb": 300
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
