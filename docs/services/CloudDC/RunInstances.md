# RunInstances

批量创建实例，其中调度策略支持：
1、指定服务器
2、基于空闲随机调度策略

支持VPC网络及AI参数面网络配置。

此接口为异步接口，实例的创建和启动不是立即完成的，通过接口 **ShowInstanceStatus** 查询实例状态为 **running** 代表实例创建成功。
接口约束：服务器**manage_state**为 **ready**

- 云服务：CloudDC（CloudDC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/instances/batch-create`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image_id
    required    string    body    镜像ID
  --name
    required    string    body    设置实例主机名称。取值范围：只能由中文字符、英文字母（a~z，A~Z）、数字（0~9）、下划线（_）、中划线（-）、点（.）组成，且长度为[1-63]个字符。
  --network_interfaces.[N].subnet_id
    required    string    body    subnet id
  --password
    required    string    body    设置实例的管理员账户初始登录密码，其中，Linux管理员账户为root，Windows管理员账户为Administrator。
  --vpc_id
    required    string    body    创建网卡所属的 VPC ID，可通过 VPC API 查询：https://support.huaweicloud.com/api-vpc/vpc_api01_0003.html。
  --description
    optional    string    body    裸机实例的描述信息，默认为空字符串。
  --max_count
    optional    integer    body    允许启动的最大实例数量。尝试启动最多该数量的实例，但实际启动数可能介于 min_count 和 max_count 之间
  --metadata.{*}
    optional    string    body    创建裸机实例的元数据。
    
    可以通过元数据自定义键值对。
    
     说明：
    如果元数据中包含了敏感数据，您应当采取适当的措施来保护敏感数据，比如限制访问范围、加密等。
    最多可注入10对键值（Key/Value）。
    主键（Key）只能由大写字母（A-Z）、小写字母（a-z）、数字（0-9）、中划线（-）、下划线（_）、冒号（:）、空格（ ）和小数点（.）组成，长度为[1-255]个字符。
        值（value）最大长度为255个字符。
  --min_count
    optional    integer    body    必须成功启动的最小实例数量。如果无法满足此数量，整个请求失败（不会启动任何实例）。
  --placement.server_id_set.[N]
    optional    array<string>    body    UUID（Universally Unique Identifier）是一个 128 位的数字，通常以 32 个十六进制数字的形式表示，分为 5 组，用连字符分隔。具体格式如下：
    
    xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
    其中：
    
    每个 x 是一个十六进制数字（0-9 或 a-f）。
    5 组的长度分别是：8 位、4 位、4 位、4 位 和 12 位。
    为了匹配这种格式的 UUID，可以使用以下正则表达式：
    
    regex
    ^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CloudDC RunInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudDC RunInstances --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "image_id": "0b982ae2-a5cc-4a3f-94d8-735d0b724f88",
    "max_count": 2,
    "metadata": {
      "{*}": "value"
    },
    "min_count": 1,
    "name": "test-name",
    "network_interfaces": [
      {
        "subnet_id": "696e4af7-e788-4dda-9866-61dcd30e0b88"
      }
    ],
    "password": "Qwe@123asda",
    "placement": {
      "server_id_set": [
        {}
      ]
    },
    "vpc_id": "4cba9711-2f53-4300-a52e-2442773acaac"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CloudDC RunInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  instances.[N].id
    string    UUID（Universally Unique Identifier）是一个 128 位的数字，通常以 32 个十六进制数字的形式表示，分为 5 组，用连字符分隔。具体格式如下：
    
    xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
    其中：
    
    每个 x 是一个十六进制数字（0-9 或 a-f）。
    5 组的长度分别是：8 位、4 位、4 位、4 位 和 12 位。
    为了匹配这种格式的 UUID，可以使用以下正则表达式：
    
    regex
    ^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
