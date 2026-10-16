# CreateFaceSet

创建用于存储人脸特征的人脸库。您最多可以创建10个人脸库，每个人脸库最大容量为10万个人脸特征。如有更大规格的需求请联系客服。

- 云服务：FRS（FRS）
- 接口版本：v2
- 请求方式：`POST 01 /v2/{{project_id}}/face-sets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Enterprise-Project-Id
    optional    string    header    企业项目ID。FRS支持通过企业项目管理（EPS）对不同用户组和用户的资源使用，进行分账。当前仅支持按需计费模式。
    
    获取方法：进入“[企业项目管理](https://console.huaweicloud.com/eps/?region=cn-north-4#/projects/list)”页面，单击企业项目名称，在企业项目详情页获取Enterprise-Project-Id（企业项目ID）。
    
    企业项目创建步骤请参见用户指南。
    > 说明：
    创建企业项目后，在传参时，有以下三类场景。
    - 携带正确的ID，正常使用FRS服务，账单的企业项目会被分类到企业ID对应的企业项目中。
    - 携带格式正确但不存在的ID，正常使用FRS服务，账单的企业项目会显示对应不存在的企业项目ID。
    - 不携带ID或格式错误ID（包含特殊字符等），正常使用FRS服务，账单的企业项目会被分类到"default"中。
  --face_set_name
    required    string    body    人脸库名称。
    建议人脸库的名称不要以下划线（_）开头，否则云监控服务会无法采集人脸数量。
  --external_fields.{*}.type
    optional    string    body    数据类型:string,integer,double,long等。
  --face_set_capacity
    optional    integer    body    人脸库最大的容量，填写1万整数倍的数字，例如：30000。
    默认为100000，最大值为100000，可通过创建新的人脸库进行扩容，每个用户可免费默认使用10个人脸库，每个人脸库容量为10万个人脸特征。如需扩容单个人脸库规模，请联系华为云客服确认扩容规模与价格。
```

## 请求示例

1. 执行 `hcloud FRS CreateFaceSet --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FRS CreateFaceSet --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "external_fields": {
      "{*}": {
        "type": "value"
      }
    },
    "face_set_capacity": 1,
    "face_set_name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud FRS CreateFaceSet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  face_set_info.face_number
    integer    人脸库当中的人脸数量。
  face_set_info.external_fields
    object    用户的自定义字段。
  face_set_info.face_set_id
    string    人脸库ID，随机生成的包含八个字符的字符串。
  face_set_info.face_set_name
    string    人脸库名称。
  face_set_info.create_date
    string    创建时间。
  face_set_info.face_set_capacity
    integer    人脸库最大的容量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "face_set_info": {
    "create_date": "2018-05-28 02:19:00",
    "external_fields": {
      "id": {
        "type": "string"
      },
      "number": {
        "type": "integer"
      },
      "timestamp": {
        "type": "long"
      }
    },
    "face_number": 0,
    "face_set_capacity": 10000,
    "face_set_id": "WYYOFIGb",
    "face_set_name": "test10"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "FRS.0002",
  "error_msg": "The authentication token is abnormal."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
