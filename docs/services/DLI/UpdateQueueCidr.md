# UpdateQueueCidr

该功能用于修改包年包月队列网段。
说明：
如果待修改网段的队列中有正在提交或正在运行的作业，或者改队列已经绑定了增强型跨源，将不支持修改网段操作。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`PUT /v1.0/{{project_id}}/queues/{{queue_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --queue_name
    required    string    path    指定删除的队列名称。
  --cidr_in_vpc
    optional    string    body    队列虚拟私有云网段。
    
    不同CU规格队列支持的网段范围：
    
    - 4cu:
    
    10.0.0.0/8 ~ 10.255.255.192/26
    
    172.16.0.0/12 ~ 172.31.255.192/26
    
    192.168.0.0/16 ~ 192.168.255.192/26
    
    - 16cu:
    
    10.0.0.0/8 ~ 10.255.255.0/24
    
    172.16.0.0/12 ~ 172.31.255.0/24
    
    192.168.0.0/16 ~ 192.168.255.0/24
    
    - 64cu:
    
    10.0.0.0/8 ~ 10.255.252.0/22
    
    172.16.0.0/12 ~ 172.31.252.0/22
    
    192.168.0.0/16 ~ 192.168.252.0/22
    
    - 128cu:
    
    10.0.0.0/8 ~ 10.255.252.0/21
    
    172.16.0.0/12 ~ 172.31.252.0/21
    
    192.168.0.0/16 ~ 192.168.252.0/21
```

## 请求示例

```bash
hcloud DLI UpdateQueueCidr --cli-profile=profileName --project_id=value --queue_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    执行请求是否成功。“true”表示请求执行成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "message": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
