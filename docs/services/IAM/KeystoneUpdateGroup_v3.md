# KeystoneUpdateGroup

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)更新用户组信息。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`PATCH /v3/groups/{{group_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --group_id
    required    string    path    待更新的用户组ID，获取方式请参见：[获取用户组ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
  --group.description
    optional    string    body    用户组描述信息，长度小于等于255字节。name与description至少填写一个。
  --group.domain_id
    optional    string    body    用户组所属账号ID，获取方式请参见：[获取账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
  --group.name
    optional    string    body    用户组名，长度小于等于128字符。name与description至少填写一个。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IAM KeystoneUpdateGroup/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM KeystoneUpdateGroup/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "group": {
      "description": "IAMDescription",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "name": "IAMGroup"
    }
  },
  "path": {
    "group_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IAM KeystoneUpdateGroup/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  group.description
    string    用户组描述信息。
  group.id
    string    用户组ID。
  group.domain_id
    string    用户组所属账号ID。
  group.name
    string    用户组名称。
  group.links.self
    string    资源链接地址。
  group.create_time
    integer    用户组创建时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "group": {
    "create_time": 1578969360636,
    "description": "IAMDescription",
    "domain_id": "d78cbac186b744899480f25bd022f468",
    "id": "077a4da48a00251f3f9dc0032103400f",
    "links": {
      "self": "https://iam.myhuaweicloud.com/v3/groups/077a4da48a00251f3f9dc0032103400f"
    },
    "name": "IAMGroup"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
