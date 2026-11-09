# CreateLakeFormationInstance

创建一个LakeFormation实例。

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/instances`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --charge_mode
    required    string    body    支付类型，postPaid为按需期，prePaid为包周期
  --name
    required    string    body    实例名称。只能包含字母、数字、下划线和中划线，且长度为4到32个字符。
  --shared
    required    boolean    body    false为物理多租；true为逻辑多租。默认为true。
  --description
    optional    string    body    实例描述。用户输入的描述，最长为255个字符。
  --enterprise_project_id
    optional    string    body    企业项目ID，只有对接了企业项目才可以填写。只能包含字母、数字和中划线，且长度为1到64个字符。
  --specs.[N].product_id
    optional    string    body    商品ID。由系统自动生成，如OFFI8XXXXXXXXXXXXXXXX4。
  --specs.[N].spec_code
    optional    string    body    规格编码。由系统自动生成，例如lakeformation.unit.basic.qps。
  --specs.[N].stride_num
    optional    integer    body    步数。QPS为每秒最大请求数步长，最小为5，步长为1。
  --tags.[N].key
    optional    string    body    键
  --tags.[N].value
    optional    string    body    值
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud LakeFormation CreateLakeFormationInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LakeFormation CreateLakeFormationInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "charge_mode": "postPaid",
    "description": "string",
    "enterprise_project_id": "01049549-82cd-4b2b-9733-ddb94350c125",
    "name": "LakeFormation_instance",
    "shared": false,
    "specs": [
      {
        "product_id": "XXXX",
        "spec_code": "hws.resource.type.lakeformation.qps",
        "stride_num": 1
      }
    ],
    "tags": [
      {
        "key": "string",
        "value": "string"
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
hcloud LakeFormation CreateLakeFormationInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  instance_id
    string    LakeFormation实例ID。
  name
    string    实例名称。
  description
    string    描述。
  enterprise_project_id
    string    企业项目ID。
  shared
    boolean    逻辑多租和物理多租的判断。false为物理多租；true为逻辑多租。
  default_instance
    boolean    是否为默认实例
  create_time
    string    实例创建时间戳
  update_time
    string    实例更新时间戳
  status
    string    实例状态,RESOURCE_PREPARATION-实例资源准备中,RUNNING-实例运行中,RESOURCE_RELEASE-实例资源释放中,DELETED-实例已释放,RESOURCE_PREPARATION_FAIL-实例资源准备失败,FROZEN_RELEASABLE-可恢复冻结,FROZEN_UNRELEASABLE-不可恢复冻结,RECOVERING-恢复中,DELETING-删除中,SCALING-扩容中,SCALE_FAIL-扩容失败
  resource_progress
    integer    资源准备进度百分比，只有当实例处于资源准备中状态时才会计算并返回该值
  resource_expected_duration
    integer    资源准备预计时长，单位分钟
  scale_progress
    integer    规格变更进度百分比，只有当实例处于规格变更中状态时才会计算并返回该值
  scale_expected_duration
    integer    规格变更预计时长，单位分钟
  in_recycle_bin
    boolean    是否在回收站
  tags.[N].key
    string    键
  tags.[N].value
    string    值
  specs.[N].product_id
    string    商品ID。由系统自动生成，如OFFI8XXXXXXXXXXXXXXXX4。
  specs.[N].spec_code
    string    规格编码。由系统自动生成，例如lakeformation.unit.basic.qps。
  specs.[N].stride_num
    integer    步数。QPS为每秒最大请求数步长，最小为5，步长为1。
  charge_mode
    string    计费模式,postPaid=按需计费,prePaid=包周期计费
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "create_time": "2022-10-08T12:49:19.000+00:00",
  "description": "string",
  "enterprise_project_id": 0,
  "in_recycle_bin": false,
  "instance_id": "01049549-82cd-4b2b-9733-ddb94350c125",
  "name": "LakeFormation_instance",
  "shared": false,
  "specs": [
    {
      "spec_code": "hws.resource.type.lakeformation.qps",
      "stride_num": 1
    }
  ],
  "status": "running",
  "update_time": "2022-10-08T12:49:19.000+00:00"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "common.01000001",
  "error_msg": "failed to read http request, please check your input, code: 400, reason: Type mismatch., cause: TypeMismatchException"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": {
    "code": "403",
    "message": "X-Auth-Token is invalid in the request",
    "title": "Forbidden"
  },
  "error_code": "403",
  "error_msg": "X-Auth-Token is invalid in the request",
  "title": "Forbidden"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "common.01000001",
  "error_msg": "response status exception, code: 404"
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
