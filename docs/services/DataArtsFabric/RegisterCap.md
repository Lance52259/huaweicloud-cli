# RegisterCap

注册CAP

- 云服务：DataArtsFabric（DataArtsFabric）
- 接口版本：v1
- 请求方式：`POST /v1/workspaces/{{workspace_id}}/caps`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    工作空间ID
  --category
    required    string    body    CAP分类： 1.RAY_CLUSTER：RAY_CLUSTER CAP, 2.KUBERAY_OPERATOR：KUBERAY_OPERATOR CAP, 3.YUANRONG： YuanRong CAP, 4.PODPOOL：Pod Pool CAP, 5.XDS：XDS CAP, 6.COLLECTOR：COLLECTOR CAP
  --format
    required    string    body    CAP格式：包括helm格式和yaml格式，取值范围为helm、yaml。
  --name
    required    string    body    一个Cap的名称，只能包含中文、字母、数字、下划线、中划线
  --architectures.[N]
    optional    array<string>    body    支持架构列表，取值范围：{x86_64, aarch64}，默认值为x86_64
  --description
    optional    string    body    描述
  --devices.[N]
    optional    array<string>    body    实例运行需要使用的硬件设备列表，取值范围：{CPU, NPU}，默认值为CPU
  --properties.{*}
    optional    string    body    扩展信息
  --version.container_softwares.[N].name
    optional    string    body    软件名称
  --version.container_softwares.[N].version
    optional    string    body    软件版本
  --version.dependency_cap_versions.[N].cap_id
    optional    string    body    CapId，32~36位的英文、数字、短横组合
  --version.dependency_cap_versions.[N].cap_version_id
    optional    string    body    CapVersionId，32~36位的英文、数字、短横组合
  --version.description
    optional    string    body    Cap版本描述
  --version.name
    optional    string    body    Cap版本号名称
  --version.path
    optional    string    body    地址
  --version.type
    optional    string    body    类型，比如OBS，未来可以支持其他来源
  --version.used_swr_images.[N]
    optional    array<string>    body    镜像信息
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsFabric RegisterCap --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabric RegisterCap --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "architectures": [
      {}
    ],
    "category": "RAY_CLUSTER",
    "description": "string",
    "devices": [
      {}
    ],
    "format": "helm",
    "name": "string",
    "properties": {
      "{*}": "value"
    },
    "version": {
      "container_softwares": [
        {
          "name": "jdk",
          "version": 1.8
        }
      ],
      "dependency_cap_versions": [
        {
          "cap_id": "0b5633ba2b904511ad514346f4d23d4b",
          "cap_version_id": "0b5633ba2b904511ad514346f4d23d4b"
        }
      ],
      "description": "string",
      "name": "v1",
      "path": "string",
      "type": "OBS",
      "used_swr_images": [
        {}
      ]
    }
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsFabric RegisterCap --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  visibility
    string    可见性：
     - PRIVATE：私有
     - PUBLIC：公共
     默认为PRIVATE
  id
    string    CapId，32~36位的英文、数字、短横组合
  name
    string    一个Cap的名称，只能包含中文、字母、数字、下划线、中划线
  description
    string    描述
  current_version.name
    string    Cap版本号名称
  current_version.description
    string    Cap版本描述
  current_version.type
    string    类型，比如OBS，未来可以支持其他来源
  current_version.path
    string    地址
  current_version.dependency_cap_versions.[N].cap_id
    string    CapId，32~36位的英文、数字、短横组合
  current_version.dependency_cap_versions.[N].cap_version_id
    string    CapVersionId，32~36位的英文、数字、短横组合
  current_version.container_softwares.[N].name
    string    软件名称
  current_version.container_softwares.[N].version
    string    软件版本
  current_version.used_swr_images.[N]
    array<string>    镜像信息
  current_version.id
    string    CapVersionId，32~36位的英文、数字、短横组合
  current_version.create_time
    string    创建时间
  current_version.create_user.domain_name
    string    账户名称
  current_version.create_user.domain_id
    string    账号ID
  current_version.create_user.user_name
    string    用户名称
  current_version.create_user.user_id
    string    用户ID
  current_version.error.error_code
    string    错误码
  current_version.error.error_msg
    string    错误描述
  current_version.error.solution_msg
    string    解决方案描述
  current_version.status
    string    状态。可选值如下：
    CREATING：创建中
    NORMAL：正常
    FAILED:失败
    DELETING：删除中
  category
    string    CAP分类： 1.RAY_CLUSTER：RAY_CLUSTER CAP, 2.KUBERAY_OPERATOR：KUBERAY_OPERATOR CAP, 3.YUANRONG： YuanRong CAP, 4.PODPOOL：Pod Pool CAP, 5.XDS：XDS CAP, 6.COLLECTOR：COLLECTOR CAP
  format
    string    CAP格式：包括helm格式和yaml格式，取值范围为helm、yaml。
  architectures.[N]
    array<string>    支持架构列表，取值范围：{x86_64, aarch64}，默认值为x86_64
  devices.[N]
    array<string>    实例运行需要使用的硬件设备列表，取值范围：{CPU, GPU, NPU}，默认值为CPU
  properties.{*}
    string    扩展信息
  create_time
    string    创建时间
  update_time
    string    更新时间
  create_user.domain_name
    string    账户名称
  create_user.domain_id
    string    账号ID
  create_user.user_name
    string    用户名称
  create_user.user_id
    string    用户ID
  update_user.domain_name
    string    账户名称
  update_user.domain_id
    string    账号ID
  update_user.user_name
    string    用户名称
  update_user.user_id
    string    用户ID
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "architectures": [
    "string"
  ],
  "category": "RAY_CLUSTER",
  "create_time": "2023-05-30T12:24:30.401Z",
  "create_user": {
    "domain_id": "0b5633ba2b904511ad514346f4d23d4b",
    "domain_name": "string",
    "user_id": "0b5633ba2b904511ad514346f4d23d4b",
    "user_name": "string"
  },
  "current_version": {
    "container_softwares": [
      {
        "name": "jdk",
        "version": 1.8
      }
    ],
    "create_time": "2023-05-30T12:24:30.401Z",
    "create_user": {
      "domain_id": "0b5633ba2b904511ad514346f4d23d4b",
      "domain_name": "string",
      "user_id": "0b5633ba2b904511ad514346f4d23d4b",
      "user_name": "string"
    },
    "dependency_cap_versions": [
      {
        "cap_id": "0b5633ba2b904511ad514346f4d23d4b",
        "cap_version_id": "0b5633ba2b904511ad514346f4d23d4b"
      }
    ],
    "description": "string",
    "error": {
      "error_code": "string",
      "error_msg": "string",
      "solution_msg": "string"
    },
    "id": "0b5633ba2b904511ad514346f4d23d4b",
    "name": "v1",
    "path": "string",
    "status": "CREATING",
    "type": "OBS",
    "used_swr_images": [
      "string"
    ]
  },
  "description": "string",
  "devices": [
    "string"
  ],
  "format": "helm",
  "id": "0b5633ba2b904511ad514346f4d23d4b",
  "name": "string",
  "properties": {
    "{*}": "string"
  },
  "update_time": "2023-05-30T12:24:30.401Z",
  "update_user": {
    "domain_id": "0b5633ba2b904511ad514346f4d23d4b",
    "domain_name": "string",
    "user_id": "0b5633ba2b904511ad514346f4d23d4b",
    "user_name": "string"
  },
  "visibility": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "common.01000001",
  "error_msg": "failed to read http request, please check your input, code: 400, reason: Type mismatch., cause: TypeMismatchException"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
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
  "error_code": 403,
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

该云服务暂无内置错误码数据。
