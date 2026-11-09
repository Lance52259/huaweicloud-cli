# ResizeServer

变更云服务器规格。

v1.1版本：指该接口兼容v1接口的功能，同时合入新功能，支持变更包年/包月弹性云服务器的规格。

注意事项：

- 该接口可以使用合作伙伴自身的AK/SK或者token调用，也可以用合作伙伴子客户的AK/SK或者token来调用。
- 如果使用AK/SK认证方式，示例代码中region请参考[地区和终端节点](https://developer.huaweicloud.com/endpoint)中“弹性云服务 ECS”下“区域”的内容，，serviceName（英文服务名称缩写）请指定为ECS。
- Endpoint请参考[地区和终端节点](https://developer.huaweicloud.com/endpoint)中“弹性云服务 ECS”下“终端节点（Endpoint）”的内容。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST /v1.1/{{project_id}}/cloudservers/{{server_id}}/resize`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    云服务器ID。
  --resize.flavorRef
    required    string    body    变更后的云服务器规格ID。
    
    可通过[查询云服务器规格变更支持列表](https://support.huaweicloud.com/api-ecs/ecs_02_0402.html)接口查询允许变更的规格列表。
  --dry_run
    optional    boolean    body    是否只预检此次请求。
    
    true：发送检查请求，不会变更云服务器规格。检查项包括是否填写了必需参数、请求格式等。
    
    如果检查不通过，则返回对应错误。
    如果检查通过，则返回202状态码。
    false：发送正常请求，通过检查后并且执行变更云服务器规格请求。
  --resize.cpu_options.hw:cpu_threads
    optional    integer    body    CPU超线程数， 决定CPU是否开启超线程。取值范围：1，2。
    
    - 1: 关闭超线程。
    - 2: 打开超线程。
    
    取值不能大于flavor中的   hw:cpu_threads，并且目标flavor配置需满足 "hw:cpu_policy": "dedicated","hw:cpu_threads": "2"需要同时满足如下条件，才能设置为“关闭超线程”
    
    - 只能在实例创建或者resize时指定。
    - 只有目标flavor的extra_specs参数：
    - 存在“hw:cpu_policy”并取值为“dedicated”。
    - 存在“hw:cpu_threads”并取值为“2”。
  --resize.dedicated_host_id
    optional    string    body    新专属主机ID（仅适用于专属主机上的弹性云服务器）。
  --resize.extendparam.isAutoPay
    optional    string    body    下单订购后，是否自动从客户的账户中支付，而不需要客户手动去进行支付。
    
    - “true”：是（自动支付）
    - “false”：否（需要客户手动支付）
    
    > 说明：
    > 
    > 当弹性云服务器是按包年包月计费时生效，该值为空时默认为客户手动支付。
  --resize.mode
    optional    string    body    取值为withStopServer ，支持开机状态下变更规格。
    
    mode取值为withStopServer时，对开机状态的云服务器执行变更规格操作，系统自动对云服务器先执行关机，再变更规格，变更成功后再执行开机。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ECS ResizeServer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS ResizeServer --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "dry_run": false,
    "resize": {
      "cpu_options": {
        "hw:cpu_threads": 1
      },
      "dedicated_host_id": "459a2b9d-804a-4745-ab19-a113bb1b6666",
      "extendparam": {
        "isAutoPay": "true"
      },
      "flavorRef": "c3.15xlarge.2",
      "mode": "string"
    }
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ECS ResizeServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_id
    string    订单号，创建包年包月的弹性云服务器时返回该参数。
  job_id
    string    任务ID，变更按需的弹性云服务器规格时返回该参数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_id": "CS1711152257C60TL"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
