# ReinstallOs

指定新OS镜像重新安装OS，此接口为异步接口，通过 **ShowInstanceStatus** 查询实例状态，当状态变为 **pending** 表明正在重装中，状态为 **running** 表明完成重装。
前提条件：Instance state为running

- 云服务：CloudDC（CloudDC）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/instances/reinstall`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --password
    required    string    body    设置实例的管理员账户初始登录密码，其中，Linux管理员账户为root，Windows管理员账户为Administrator。
  --image_id
    optional    string    body    镜像ID，非必填，不传默认使用当前镜像ID
  --instance_id_set.[N]
    optional    array<string>    body    **参数解释**：
    实例ID
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CloudDC ReinstallOs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudDC ReinstallOs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "image_id": "01939592-e8fe-7d9b-9332-4589486377a4",
    "instance_id_set": [
      {}
    ],
    "password": "Qwe@123asda"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CloudDC ReinstallOs --cli-profile=profileName --cli-jsonInput=request.json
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
