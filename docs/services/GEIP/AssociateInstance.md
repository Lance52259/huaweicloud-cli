# AssociateInstance

绑定后端实例

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/global-eips/{{global_eip_id}}/associate-instance`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Apig-AppCode
    required    string    header    the jwt token. get it from API-GW service
  --binding-instance-service
    optional    string    header    绑定接口可以加，标识请求是从哪个服务调过来的
  --domain_id
    required    string    path    租户账号ID，获取租户账号ID请参见[租户账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)
  --global_eip_id
    required    string    path    全域弹性公网IP的ID
  --dry_run
    optional    boolean    body    -
  --global_eip.associate_instance_info.instance_id
    optional    string    body    实例ID
  --global_eip.associate_instance_info.instance_type
    optional    string    body    支持绑定的实例类型
  --global_eip.associate_instance_info.project_id
    optional    string    body    项目ID，获取项目ID请参见[获取项目ID](https://support.huaweicloud.com/api-vpc/vpc_api_0011.html)
  --global_eip.associate_instance_info.region
    optional    string    body    region
  --global_eip.associate_instance_info.service_id
    optional    string    body    服务id
  --global_eip.associate_instance_info.service_type
    optional    string    body    服务类型
  --global_eip.gc_bandwidth_info.bandwidth
    optional    integer    body    域间带宽值
  --global_eip.gc_bandwidth_info.charge_mode
    optional    string    body    计费模式
  --global_eip.gc_bandwidth_info.description
    optional    string    body    骨干带宽描述信息
  --global_eip.gc_bandwidth_info.enterprise_project_id
    optional    string    body    - 企业项目ID。最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。
    - 创建全域弹性公网IP时，给全域弹性公网IP绑定企业项目ID。
    - 不指定该参数时，默认值是 0
    - 关于企业项目ID的获取及企业项目特性的详细信息，请参见[《企业管理用户指南》](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0126101490.html)。
  --global_eip.gc_bandwidth_info.id
    optional    string    body    骨干带宽的ID
  --global_eip.gc_bandwidth_info.local_area
    optional    string    body    骨干带宽的两端之一：A点
  --global_eip.gc_bandwidth_info.name
    optional    string    body    - 功能说明：骨干带宽的名称
    - 取值范围：1-64，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  --global_eip.gc_bandwidth_info.remote_area
    optional    string    body    骨干带宽的两端之一：B点
  --global_eip.gc_bandwidth_info.size
    optional    integer    body    域间带宽大小
  --global_eip.gc_bandwidth_info.tags.[N].key
    optional    string    body    - 功能说明：标签名称
    - 约束：
      - 创建的预定义标签如果与已有的预定义标签完全相同，则会覆盖已有的预定义标签；若只有“键”相同，“值”不同，则为新创建的预定义标签。
      - 键的长度最大36字符，由英文字母、数字、下划线、中划线、中文字符组成。
      - 单个资源最多可以添加20个标签。
  --global_eip.gc_bandwidth_info.tags.[N].value
    optional    string    body    - 功能说明：标签值
    - 约束：
      - 值的长度最大43字符，由英文字母、数字、下划线、点、中划线、中文字符组成。
  --global_eip.gc_bandwidth_info.type
    optional    string    body    骨干带宽类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GEIP AssociateInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP AssociateInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "dry_run": true,
    "global_eip": {
      "associate_instance_info": {
        "instance_id": "string",
        "instance_type": "string",
        "project_id": "string",
        "region": "string",
        "service_id": "string",
        "service_type": "string"
      },
      "gc_bandwidth_info": {
        "bandwidth": 0,
        "charge_mode": "bwd",
        "description": "string",
        "enterprise_project_id": "string",
        "id": "string",
        "local_area": "string",
        "name": "string",
        "remote_area": "string",
        "size": 0,
        "tags": [
          {
            "key": "string",
            "value": "string"
          }
        ],
        "type": "Region"
      }
    }
  },
  "path": {
    "domain_id": "value",
    "global_eip_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GEIP AssociateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  global_eip
    string    全域弹性公网IP信息
  global_eip.id
    string    全域弹性公网IP的ID
  global_eip.name
    string    - 功能说明：全域弹性公网IP名称
    - 取值范围：1-64，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  job_id
    string    本次请求的job id
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "global_eip": {
    "id": "b8b52c82-e9b2-4142-83c4-778b62c304e5",
    "name": "geip-12e6"
  },
  "job_id": "08ed7233-4bb4-4530-bf42-aac7a3b0b719"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
