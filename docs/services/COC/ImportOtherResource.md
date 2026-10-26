# ImportOtherResource

管理线下设备提供IDC离线资源纳管功能-导入IDC离线资源。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/other-resources/import`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --file
    required    file    formData    **参数解释：**
    上传的物理机/虚拟机/中间件设备下载模板excel（相关的设备信息）。
    **约束限制：**
    不涉及。
    **取值范围：**
    物理机/虚拟机/中间件设备下载模板excel（相关的设备信息）。
    **默认取值：**
    不涉及。
  --region_id
    required    string    formData    **参数解释：**
    区域id。
    **约束限制：**
    不涉及。
    **取值范围：**
    字符串，长度在[0,64]之间。
    **默认取值：**
    不涉及。
  --type
    required    string    formData    **参数解释：**
    导入类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - vm：虚拟机。
    - PM：物理机。
    - Middleware：中间件设备。
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC ImportOtherResource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ImportOtherResource --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "formData": {
    "file": "path/to/file",
    "region_id": "value",
    "type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC ImportOtherResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success
    integer    **参数解释：**
    成功数即excel表中数据通过校验成功的数据条数。
    **取值范围：**
    不涉及。
  total
    integer    **参数解释：**
    总条数即excel表中数据的总数据条数。
    **取值范围：**
    不涉及。
  error_list.[N]
    array<string>    **参数解释：**
    失败信息集合即excel表格中校验失败报错信息组合。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "value": {
    "data": {
      "errorList": [],
      "success": 25,
      "total": 25
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
