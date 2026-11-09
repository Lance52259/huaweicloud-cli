# CheckStarRocksResource

StarRocks资源检查。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/starrocks/resource-check`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --action
    required    string    body    校验类型，仅支持校验创建实例。
  --resource.availability_zone_mode
    required    string    body    可用区类型，目前仅支持single。
  --resource.be_flavor_ref
    required    string    body    BE规格码。
  --resource.be_node_num
    required    integer    body    BE节点数量。
  --resource.enterprise_project_id
    required    string    body    企业项目ID。
  --resource.fe_flavor_ref
    required    string    body    FE规格码。
  --resource.fe_node_num
    required    integer    body    FE节点数量。
  --resource.instance_num
    required    integer    body    实例数量。
  --resource.mode
    required    string    body    实例部署模式。
  --resource.subnet_id
    required    string    body    HTAP实例子网即TaurusDB实例子网。
    获取方法请参见[获取子网ID](https://support.huaweicloud.com/api-vpc/vpc_subnet01_0003.html)。
  --resource.availability_zone
    optional    string    body    可用区码。选填，校验可用区码是否正确。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB CheckStarRocksResource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB CheckStarRocksResource --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "createInstance",
    "resource": {
      "availability_zone": "cn-southwest-244d",
      "availability_zone_mode": "single",
      "be_flavor_ref": "gaussdb.sr-be.8xlarge.x86.4",
      "be_node_num": 3,
      "enterprise_project_id": 0,
      "fe_flavor_ref": "gaussdb.sr-fe.16xlarge.x86.4",
      "fe_node_num": 3,
      "instance_num": 1,
      "mode": "Cluster",
      "subnet_id": "8926baca-467a-4556-8603-b4077805ff9d"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB CheckStarRocksResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    boolean    检查结果。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": true
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200082",
  "error_msg": "The available IP addresses in the selected subnet are insufficient."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200082",
  "error_msg": "The available IP addresses in the selected subnet are insufficient."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
