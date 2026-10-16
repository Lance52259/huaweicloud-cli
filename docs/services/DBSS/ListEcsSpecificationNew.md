# ListEcsSpecificationNew

查询ECS服务器规格信息

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/audit/specification`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image_business_type
    optional    integer    query    **参数解释**：
    镜像类型。
    **约束限制**：
    以取值范围为准
    **取值范围**：
    - 1：运维
    - 2：加密
    - 3：审计
    **默认取值**：
      不传则默认为审计
```

## 请求示例

```bash
hcloud DBSS ListEcsSpecificationNew --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  specifications.[N].azs.[N]
    array<string>    ECS规格所在的可用区集合
  specifications.[N].id
    string    规格ID
  specifications.[N].level
    string    规格等级，支持的等级以局点配置为准。
    - entry：入门版
    - low：基础版
    - medium：专业版
    - high：高级版
  specifications.[N].name
    string    规格名称
  specifications.[N].proxy
    integer    规格可添加的数据库数量
  specifications.[N].ram
    integer    内存
  specifications.[N].vcpus
    integer    CPU
  specifications.[N].az_type
    string    可用区类型
    - DEDICATED：大网
    - DEC：边缘小站
    - EDGE：专属
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "specifications": [
    {
      "azs": [
        "cn-cmcc1a-01"
      ],
      "id": "s2.xlarge.4",
      "level": "low",
      "name": "s2.xlarge.4",
      "proxy": 3,
      "ram": 16384,
      "vcpus": 4
    },
    {
      "azs": [
        "cn-cmcc1a-01"
      ],
      "id": "s2.2xlarge.4",
      "level": "medium",
      "name": "s2.2xlarge.4",
      "proxy": 6,
      "ram": 32768,
      "vcpus": 8
    },
    {
      "azs": [
        "cn-cmcc1a-01",
        "cn-cmcc1b-01"
      ],
      "id": "s3.4xlarge.4",
      "level": "high",
      "name": "s3.4xlarge.4",
      "proxy": 30,
      "ram": 65536,
      "vcpus": 16
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
