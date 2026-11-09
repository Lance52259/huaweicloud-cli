# CreateAccelerator

创建全球加速器。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`POST /v1/accelerators`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --accelerator.enterprise_project_id
    required    string    body    租户的企业项目ID，最大长度36个字符，带"-"连字符的UUID格式，或者是字符串"0"。"0"表示默认企业项目。
  --accelerator.ip_sets.[N].area
    required    string    body    地区，取值：
    - OUTOFCM：中国大陆以外
    - CM：中国大陆
  --accelerator.ip_sets.[N].ip_type
    required    string    body    IP地址类型。
    约束限制：
    支持单独配置IPV4或同时配置IPV4和IPV6。
    取值范围：IPV4、IPV6
  --accelerator.name
    required    string    body    全球加速器名称，取值范围：1~64个字符之间，只能由数字、字母、中划线和中文组成。
  --accelerator.description
    optional    string    body    全球加速器描述信息，取值范围：0~255个字符之间，禁止输入字符：<>。
  --accelerator.tags.[N].key
    optional    string    body    标签键，取值范围：
    - key不能为空，长度1~128个字符（中文也可以输入128个字符）。
    - 可用 UTF-8 格式表示的字母（包含中文）、数字和空格，以及以下字符_ . : = + - @。
    - _sys_开头属于系统标签，租户不能输入。
  --accelerator.tags.[N].value
    optional    string    body    标签值，取值范围：
    - 长度0~255个字符（中文也可以输入255个字符）。
    - 可用 UTF-8 格式表示的字母（包含中文）、数字和空格，以及以下字符_ . : / = + - @。
    - 资源标签值可以为空（empty or null）。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GA CreateAccelerator --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GA CreateAccelerator --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "accelerator": {
      "description": "accelerator description",
      "enterprise_project_id": "0aad99bc-f5f6-4f78-8404-c598d76b0ed2",
      "ip_sets": [
        {
          "area": "OUTOFCM",
          "ip_type": "IPV4"
        }
      ],
      "name": "accelerator1",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        }
      ]
    }
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GA CreateAccelerator --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  accelerator.id
    string    全球加速器ID。
  accelerator.name
    string    全球加速器名称，取值范围：1~64个字符之间，只能由数字、字母、中划线和中文组成。
  accelerator.description
    string    全球加速器描述信息，取值范围：0~255个字符之间，禁止输入字符：<>。
  accelerator.status
    string    配置状态，取值：
    - ACTIVE：运行中
    - PENDING：待定
    - ERROR：错误
    - DELETING：正在删除
  accelerator.ip_sets.[N].ip_type
    string    IP地址类型。
    取值范围：IPV4、IPV6
  accelerator.ip_sets.[N].ip_address
    string    IP地址。
  accelerator.ip_sets.[N].area
    string    地区，取值：
    - OUTOFCM：中国大陆以外
    - CM：中国大陆
  accelerator.created_at
    string    创建时间。
  accelerator.updated_at
    string    更新时间。
  accelerator.domain_id
    string    租户ID。
  accelerator.enterprise_project_id
    string    租户的企业项目ID。
  accelerator.flavor_id
    string    规格ID。
  accelerator.frozen_info.status
    integer    云服务或资源实例状态，取值：
    - 0：解冻/正常（云服务恢复正常）。
    - 1：冻结（资源和数据会保留，但租户无法再正常使用云服务）。
    - 2：删除/终止（资源和数据将清除）。
  accelerator.frozen_info.effect
    integer    在冻结/解冻操作下，取值：
    - 1（默认值）：冻结可释放。
    - 2：冻结不可释放。
    - 3：冻结后不可续费。
  accelerator.frozen_info.scene.[N]
    array<string>    更新云服务状态的业务场景，取值：
    - ARREAR（默认值）：欠费场景。为正常的运营业务场景，包括包周期资源到期、按需资源扣费失败。
    - POLICE：公安冻结场景。
    - ILLEGAL：违规冻结场景。
    - VERIFY：客户未实名认证冻结场景。
    - PARTNER：合作伙伴冻结（合作伙伴冻结子客户资源）。
  accelerator.tags.[N].key
    string    标签键，取值范围：
    - key不能为空，长度1~128个字符（中文也可以输入128个字符）。
    - 可用 UTF-8 格式表示的字母（包含中文）、数字和空格，以及以下字符_ . : = + - @。
    - _sys_开头属于系统标签，租户不能输入。
  accelerator.tags.[N].value
    string    标签值，取值范围：
    - 长度0~255个字符（中文也可以输入255个字符）。
    - 可用 UTF-8 格式表示的字母（包含中文）、数字和空格，以及以下字符_ . : / = + - @。
    - 资源标签值可以为空（empty or null）。
  request_id
    string    请求ID。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "accelerator": {
    "created_at": "2019-01-08T01:21:37.151Z",
    "description": "accelerator description",
    "domain_id": "99a3fff0d03c428eac3678da6a7d0f24",
    "enterprise_project_id": "0aad99bc-f5f6-4f78-8404-c598d76b0ed2",
    "flavor_id": "00000000-0000-0000-0000-000000000000",
    "frozen_info": {
      "effect": 1,
      "scene": [
        "ARREAR",
        "POLICE"
      ],
      "status": 2
    },
    "id": "ac1bf54f-6a23-4074-af77-800648d25bc8",
    "ip_sets": [
      {
        "area": "OUTOFCM",
        "ip_address": "208.188.100.1",
        "ip_type": "IPV4"
      }
    ],
    "name": "acceleratorName",
    "status": "ACTIVE",
    "tags": [
      {
        "key": "tagKey",
        "value": "tagValue"
      }
    ],
    "updated_at": "2019-01-08T01:21:37.151Z"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
