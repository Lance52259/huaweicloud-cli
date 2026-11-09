# CreateCluster

创建密码服务集群
> 调用接口之后返回订单ID，需要到“待支付订单里面”支付成功之后才能创建密码服务集群。

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/dew/cpcs/cluster`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --az
    required    string    body    az
  --charging_mode
    required    integer    body    计费模式
     - 0：包年/包月。
  --cluster_name
    required    string    body    集群名称
  --is_auto_renew
    required    integer    body    是否自动续费
  --period_num
    required    integer    body    周期数量
  --period_product_id
    required    string    body    产品id
  --period_resource_spec_code
    required    string    body    产品规格code
  --period_type
    required    integer    body    周期类型
     - 2：月。
     - 3：年。
  --region_id
    required    string    body    局点ID
  --service_type
    required    string    body    服务类型
     - ENCRYPT_DECRYPT：加解密服务。
     - SIGN_VERIFY：签名验签服务。
     - KMS：密钥管理服务。
     - TIMESTAMP：时间戳服务。
     - COLLA_SIGN：协同签名服务。
     - OTP：动态令牌服务。
     - DB_ENCRYPT：数据库加密服务。
     - FILE_ENCRYPT：文件加密服务。
     - DIGIT_SEAL：电子签章服务。
     - SSL_VPN：SSL_VPN服务。
     - IAS：身份认证服务。
  --share_type
    required    string    body    共享类型
     - EXCLUSIVE：应用独享。
     - SHARED：应用共享。
  --subscription_num
    required    integer    body    实例数量
  --app_id
    optional    string    body    应用id
  --enterprise_project_id
    optional    string    body    企业项目id
  --image_id
    optional    string    body    镜像id
  --promotion_info
    optional    string    body    折扣
  --type
    optional    string    body    实例类型
     - SINGLE：单机。
     - STANDBY：主备。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CPCS CreateCluster --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPCS CreateCluster --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_id": "ea04bbba983d461a9ac8759074d5f6e0",
    "az": "AUTO-AZ",
    "charging_mode": 0,
    "cluster_name": "0719",
    "enterprise_project_id": "0",
    "image_id": "00ee2d5f-3f56-4729-8315-b10ed7724324",
    "is_auto_renew": 0,
    "period_num": 1,
    "period_product_id": "OFFI1015101891137228800",
    "period_resource_spec_code": "cpcs.crypto.instance.standard",
    "period_type": 2,
    "promotion_info": "",
    "region_id": "test-region",
    "service_type": "SSL_VPN",
    "share_type": "EXCLUSIVE",
    "subscription_num": 1,
    "type": "SINGLE"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CPCS CreateCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_id
    string    集群订单ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
