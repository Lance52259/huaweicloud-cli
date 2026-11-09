# UpdateServerName

该功能用来修改SMS服务端的源端信息，方便用户对源端进行管理。

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`PUT /v3/sources/{{source_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --source_id
    required    string    path    源端服务器在主机迁移服务中的ID
  --disks.[N].adjust_size
    optional    integer    body    调整大小
  --disks.[N].id
    optional    string    body    磁盘ID
  --disks.[N].need_migration
    optional    boolean    body    磁盘名称
  --disks.[N].physical_volumes.[N].adjust_size
    optional    integer    body    调整大小
  --disks.[N].physical_volumes.[N].id
    optional    string    body    数据库ID
  --disks.[N].physical_volumes.[N].need_migration
    optional    boolean    body    是否迁移
  --migprojectid
    optional    string    body    源端服务器修改后所属的迁移项目ID
  --name
    optional    string    body    源端服务器修改后的名字
  --volume_groups.[N].adjust_size
    optional    integer    body    调整大小
  --volume_groups.[N].id
    optional    string    body    卷组ID
  --volume_groups.[N].logical_volumes.[N].adjust_size
    optional    integer    body    调整大小
  --volume_groups.[N].logical_volumes.[N].id
    optional    string    body    逻辑卷ID
  --volume_groups.[N].logical_volumes.[N].need_migration
    optional    boolean    body    是否迁移
  --volume_groups.[N].need_migration
    optional    boolean    body    是否迁移
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SMS UpdateServerName --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMS UpdateServerName --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "disks": [
      {
        "adjust_size": 0,
        "id": "string",
        "need_migration": true,
        "physical_volumes": [
          {
            "adjust_size": 0,
            "id": "string",
            "need_migration": true
          }
        ]
      }
    ],
    "migprojectid": "string",
    "name": "string",
    "volume_groups": [
      {
        "adjust_size": 0,
        "id": "string",
        "logical_volumes": [
          {
            "adjust_size": 0,
            "id": "string",
            "need_migration": true
          }
        ],
        "need_migration": true
      }
    ]
  },
  "path": {
    "source_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SMS UpdateServerName --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    修改指定ID的源端服务器信息成功
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{}"
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "SMS.9004",
      "error_msg": "You do not have permission to perform action XXX on resource XXX."
    }
  ],
  "encoded_authorization_message": "XXXXXX",
  "error_code": "SMS.9004",
  "error_msg": "The current account does not have the permission to execute policy. You do not have permission to perform action XXX on resource XXX.",
  "error_param": [
    "You do not have permission to perform action XXX on resource XXX."
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
