# UpdateCodeGate

根据任务ID设置任务的致命问题数、严重问题数、一般问题数和提示问题数的质量门禁，在检查完成后，超过门禁阈值将提示门禁结果为Failed。

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`PUT /v1/task/code-gate`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --operator
    optional    string    header    **参数解释：**
    操作者。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --id
    required    string    body    **参数解释：**
    任务ID，即新建检查任务接口的返回值，每个代码检查任务及其下的分支任务、通过API创建的增量任务都有唯一的任务ID。即[[查询任务列表](https://support.huaweicloud.com/api-codecheck/ShowTasksList.html)](tag:hws)[[查询任务列表](https://support.huaweicloud.com/intl/zh-cn/api-codecheck/ShowTasksList.html)](tag:hws_hk)[查询任务列表](tag:hcs,hcs_sm)接口响应中的id字段。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为[1~32]个字符。
    **默认取值：**
    不涉及。
  --reviewData.[N].compareType
    required    string    body    **参数解释：**
    运算逻辑。
    **约束限制：**
    不涉及。
    **取值范围：**
    取值为"≤"。
    **默认取值：**
    不涉及。
  --reviewData.[N].isCheck
    required    integer    body    **参数解释：**
    门禁开关。
    **约束限制：**
    不涉及。
    **取值范围：**
    - 0：关闭门禁。
    - 1：打开门禁。
    **默认取值：**
    不涉及。
  --reviewData.[N].name
    required    string    body    **参数解释：**
    门禁项。
    **约束限制：**
    不涉及。
    **取值范围：**
    - 致命问题数。
    - 严重问题数。
    - 一般问题数。
    - 提示问题数。
    **默认取值：**
    不涉及。
  --reviewData.[N].value
    required    integer    body    **参数解释：**
    门禁阈值。
    **约束限制：**
    不涉及。
    **取值范围：**
    ≥0
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsCheck UpdateCodeGate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsCheck UpdateCodeGate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "id": "value",
    "reviewData": [
      {
        "compareType": "value",
        "isCheck": 1,
        "name": "value",
        "value": 1
      }
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsCheck UpdateCodeGate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "httpStatus": "OK",
  "result": "更新门禁配置成功",
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CC.xxxxxxxx.400",
  "error_msg": "请求参数校验失败,请检查请求参数是否正确"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CC.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
