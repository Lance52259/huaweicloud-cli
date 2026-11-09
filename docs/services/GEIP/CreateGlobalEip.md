# CreateGlobalEip

创建全域弹性公网IP

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/global-eips`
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
  --global_eip.access_site
    required    string    body    接入点信息
  --global_eip.geip_pool_name
    required    string    body    全域弹性公网IP池子名称
  --dry_run
    optional    boolean    body    -
  --global_eip.description
    optional    string    body    - 功能说明：用户自定义的资源描述
    - 约束：
      - 值的长度最大512字符，由数字、字母、中文、_(下划线)、-（中划线）、.（点）组成。
  --global_eip.enterprise_project_id
    optional    string    body    - 企业项目ID。最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。
    - 创建全域弹性公网IP时，给全域弹性公网IP绑定企业项目ID。
    - 不指定该参数时，默认值是 0
    - 关于企业项目ID的获取及企业项目特性的详细信息，请参见[《企业管理用户指南》](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0126101490.html)。
  --global_eip.internet_bandwidth_id
    optional    string    body    全域公网带宽的ID
  --global_eip.name
    optional    string    body    - 功能说明：全域弹性公网IP段名称
    - 取值范围：1-64，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  --global_eip.tags.[N].key
    optional    string    body    - 功能说明：标签名称
    - 约束：
      - 创建的预定义标签如果与已有的预定义标签完全相同，则会覆盖已有的预定义标签；若只有“键”相同，“值”不同，则为新创建的预定义标签。
      - 键的长度最大36字符，由英文字母、数字、下划线、中划线、中文字符组成。
      - 单个资源最多可以添加20个标签。
  --global_eip.tags.[N].value
    optional    string    body    - 功能说明：标签值
    - 约束：
      - 值的长度最大43字符，由英文字母、数字、下划线、点、中划线、中文字符组成。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GEIP CreateGlobalEip --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP CreateGlobalEip --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "dry_run": true,
    "global_eip": {
      "access_site": "string",
      "description": "string",
      "enterprise_project_id": "string",
      "geip_pool_name": "string",
      "internet_bandwidth_id": "string",
      "name": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ]
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GEIP CreateGlobalEip --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  job_id
    string    本次请求的job id
  global_eip
    string    创建成功返回的响应对象
  global_eip.id
    string    全域弹性公网IP的ID
  global_eip.name
    string    - 功能说明：全域弹性公网IP段名称
    - 取值范围：1-64，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "global_eip": {
    "id": "16392308-2b92-4c2c-8935-296e5dfbe487",
    "name": "geip-981f"
  },
  "job_id": "1318b3c3-75a1-46e7-845f-0562d07de7e0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
