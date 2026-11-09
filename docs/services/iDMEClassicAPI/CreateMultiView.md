# CreateMultiView

本接口用于勾选了“多维视图&多维分支”的MV模型创建数据实例。创建实例时给视图属性赋不同视图属性表示实例所属的视图。视图属性为NULL表示的是默认视图，若创建、更新、修订等MV模型特有接口不指定视图参数则表示操作的视图属性为NULL的视图。

- 云服务：iDMEClassicAPI（iDMEClassicAPI）
- 接口版本：v1
- 请求方式：`POST /rdm_{{identifier}}_app/publicservices/api/{{mvModelName}}/create`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --identifier
    required    string    path    应用ID，用于指定实例所属的应用。
  --mvModelName
    required    string    path    **参数解释：**
    
    数据模型的英文名称。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    以大写字母开头，只能包含字母、数字、“_”，且长度为1-60个字符。
    
    **默认取值：**
    
    不涉及。
  --applicationId
    optional    string    body    **参数解释：**
    
    应用ID，用于指定实例所属的应用。
    当URL路径中已能明确应用上下文时，此参数可不传。
    获取方法请参见[获取租户下的应用清单 - ListApps](https://support.huaweicloud.com/api-idme/ListApps.html)。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    - 于2023年06月01日之前创建的应用：由英文字母和数字组成，长度为1-36个字符。
    - 于2023年06月01日之后创建的应用：由英文字母和数字组成，且长度为32个字符。
    
    **默认取值：**
    
    不涉及。
  --params.branch.createTime
    optional    string    body    创建时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
  --params.branch.creator
    optional    string    body    创建者。
  --params.branch.id
    optional    string    body    唯一标识。
  --params.branch.lastUpdateTime
    optional    string    body    最后更新时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
  --params.branch.modifier
    optional    string    body    更新者。
  --params.branch.rdmExtensionType
    optional    string    body    扩展类型。
  --params.branch.tenant.clazz
    optional    string    body    **参数解释：**
    
    类名，用于指定引用对象的类类型。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.branch.tenant.id
    optional    string    body    **参数解释：**
    
    数据实例ID，用于唯一标识引用的数据实例。
    获取方法请参见[分页查询实例 - ShowFindUsingPost](https://support.huaweicloud.com/api-idme/ShowFindUsingPost.html)。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    -9223372036854775808到9223372036854775807的整数。
    
    **默认取值：**
    
    不涉及。
  --params.checkOutTime
    optional    string    body    检出时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
  --params.checkOutUserName
    optional    string    body    检出人。
  --params.createTime
    optional    string    body    创建时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
  --params.creator
    optional    string    body    创建者。
  --params.description
    optional    string    body    描述信息。
  --params.id
    optional    string    body    唯一标识。
  --params.item.clazz
    optional    string    body    **参数解释：**
    
    类名，用于指定引用对象的类类型。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.item.id
    optional    string    body    **参数解释：**
    
    数据实例ID，用于唯一标识引用的数据实例。
    获取方法请参见[分页查询实例 - ShowFindUsingPost](https://support.huaweicloud.com/api-idme/ShowFindUsingPost.html)。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    -9223372036854775808到9223372036854775807的整数。
    
    **默认取值：**
    
    不涉及。
  --params.kiaguid
    optional    string    body    关键信息资产ID。
  --params.lastUpdateTime
    optional    string    body    最后更新时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
  --params.master.createTime
    optional    string    body    创建时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
  --params.master.creator
    optional    string    body    创建者。
  --params.master.id
    optional    string    body    唯一标识。
  --params.master.lastUpdateTime
    optional    string    body    最后更新时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
  --params.master.modifier
    optional    string    body    更新者。
  --params.master.rdmExtensionType
    optional    string    body    扩展类型。
  --params.master.tenant.clazz
    optional    string    body    **参数解释：**
    
    类名，用于指定引用对象的类类型。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.master.tenant.id
    optional    string    body    **参数解释：**
    
    数据实例ID，用于唯一标识引用的数据实例。
    获取方法请参见[分页查询实例 - ShowFindUsingPost](https://support.huaweicloud.com/api-idme/ShowFindUsingPost.html)。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    -9223372036854775808到9223372036854775807的整数。
    
    **默认取值：**
    
    不涉及。
  --params.modifier
    optional    string    body    更新者。
  --params.name
    optional    string    body    中文名称。
  --params.rdmExtensionType
    optional    string    body    扩展类型。
  --params.securityLevel
    optional    string    body    安全密级。
    - internal：内部公开。
    - secret：秘密。
    - confidential：机密。
    - top_secret：绝密。
  --params.tenant.clazz
    optional    string    body    **参数解释：**
    
    类名，用于指定引用对象的类类型。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.tenant.id
    optional    string    body    **参数解释：**
    
    数据实例ID，用于唯一标识引用的数据实例。
    获取方法请参见[分页查询实例 - ShowFindUsingPost](https://support.huaweicloud.com/api-idme/ShowFindUsingPost.html)。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    -9223372036854775808到9223372036854775807的整数。
    
    **默认取值：**
    
    不涉及。
  --params.workingCopy
    optional    boolean    body    是否已检出。
    - true：已检出。
    - false：未检出。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud iDMEClassicAPI CreateMultiView --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud iDMEClassicAPI CreateMultiView --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "applicationId": "04219627d6794f37ae26e8aba250415d",
    "params": {
      "branch": {
        "createTime": "2023-12-02T03:03:07.695+0000",
        "creator": "Tester XXX",
        "id": "548451844855177216",
        "lastUpdateTime": "2023-12-02T03:03:07.695+0000",
        "modifier": "Tester XXX",
        "rdmExtensionType": "VersionModelBranchCreateDTO",
        "tenant": {
          "clazz": "tenant",
          "id": -1
        }
      },
      "checkOutTime": "2023-12-02T03:03:07.695+0000",
      "checkOutUserName": "Tester XXX",
      "createTime": "2023-12-02T03:03:07.695+0000",
      "creator": "Tester XXX",
      "description": "description",
      "id": "548451844855177216",
      "item": {
        "clazz": "tenant",
        "id": -1
      },
      "kiaguid": 548451844855177216,
      "lastUpdateTime": "2023-12-02T03:03:07.695+0000",
      "master": {
        "createTime": "2023-12-02T03:03:07.695+0000",
        "creator": "Tester XXX",
        "id": "548451844855177216",
        "lastUpdateTime": "2023-12-02T03:03:07.695+0000",
        "modifier": "Tester XXX",
        "rdmExtensionType": "VersionModelMasterCreateDTO",
        "tenant": {
          "clazz": "tenant",
          "id": -1
        }
      },
      "modifier": "Tester XXX",
      "name": "zhangsan",
      "rdmExtensionType": "VersionModelCreateDTO",
      "securityLevel": "internal",
      "tenant": {
        "clazz": "tenant",
        "id": -1
      },
      "workingCopy": false
    }
  },
  "path": {
    "identifier": "value",
    "mvModelName": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud iDMEClassicAPI CreateMultiView --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    **参数解释：**
    
    请求结果。
    
    **取值范围：**
    
    - SUCCESS：请求成功。
    - FAIL：请求失败。
  data.[N].id
    string    **参数解释：**
    
    视图实例的唯一标识。
    
    **取值范围：**
    
    -9223372036854775808到9223372036854775807的整数。
  data.[N].name
    string    **参数解释：**
    
    视图中文名称。
    
    **取值范围：**
    
    不涉及。
  data.[N].description
    string    **参数解释：**
    
    视图描述信息。
    
    **取值范围：**
    
    不涉及。
  data.[N].className
    string    **参数解释：**
    
    数据模型的类名称。
    
    **取值范围：**
    
    不涉及。
  data.[N].creator
    string    **参数解释：**
    
    视图的创建者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].createTime
    string    **参数解释：**
    
    视图的创建时间，使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].modifier
    string    **参数解释：**
    
    视图的更新者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].lastUpdateTime
    string    **参数解释：**
    
    视图最后更新时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].rdmVersion
    integer    **参数解释：**
    
    系统版本号。
    
    **取值范围：**
    
    不涉及。
  data.[N].rdmDeleteFlag
    integer    **参数解释：**
    
    软删除标识。
    
    **取值范围：**
    
    - 0：表示未删除。
    - 1：表示已删除。
  data.[N].rdmExtensionType
    string    **参数解释：**
    
    扩展类型，标识数据模型的扩展分类。
    
    **取值范围：**
    
    不涉及。
  data.[N].kiaguid
    string    **参数解释：**
    
    KIA密级。
    
    **取值范围：**
  data.[N].securityLevel
    string    **参数解释：**
    
    安全密级。
    
    **取值范围：**
    
    - internal：内部公开。
    - secret：秘密。
    - confidential：机密。
    - top_secret：绝密。
  data.[N].version
    string    **参数解释：**
    
    版本号，标识该视图的版本标识。
    
    **取值范围：**
    
    不涉及。
  data.[N].versionCode
    integer    **参数解释：**
    
    业务版本内码，用于系统内部版本管理。
    
    **取值范围：**
    
    不涉及。
  data.[N].iteration
    integer    **参数解释：**
    
    迭代版本号，标识该视图在当前版本下的迭代次数。
    
    **取值范围：**
    
    不涉及。
  data.[N].latest
    boolean    **参数解释：**
    
    是否为最新版本。
    
    **取值范围：**
    
    - true：是最新版本。
    - false：不是最新版本。
  data.[N].latestVersion
    boolean    **参数解释：**
    
    是否为最新修订版本。
    
    **取值范围：**
    
    - true：是最新修订版本。
    - false：不是最新修订版本。
  data.[N].latestIteration
    boolean    **参数解释：**
    
    是否为最新迭代版本。
    
    **取值范围：**
    
    - true：是最新迭代版本。
    - false：不是最新迭代版本。
  data.[N].workingCopy
    boolean    **参数解释：**
    
    是否已检出。
    
    **取值范围：**
    
    - true：已检出。
    - false：未检出。
  data.[N].workingState.alias
    string    **参数解释：**
    
    工作状态别名，用于系统内部的状态标。
    
    **取值范围：**
    
    不涉及。
  data.[N].workingState.cnName
    string    **参数解释：**
    
    工作状态中文名称。
    
    **取值范围：**
    
    不涉及。
  data.[N].workingState.code
    string    **参数解释：**
    
    工作状态编码。
    
    **取值范围：**
    
    不涉及。
  data.[N].workingState.enName
    string    **参数解释：**
    
    工作状态英文名称。
    
    **取值范围：**
    
    不涉及。
  data.[N].checkOutUserName
    string    **参数解释：**
    
    检出人。
    
    **取值范围：**
    
    不涉及。
  data.[N].checkOutTime
    string    **参数解释：**
    
    检出时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].preVersionId
    string    **参数解释：**
    
    前序版本实例ID。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.className
    string    **参数解释：**
    
    类名。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.createTime
    string    **参数解释：**
    
    创建时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.creator
    string    **参数解释：**
    
    创建者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.id
    string    **参数解释：**
    
    唯一标识。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    -9223372036854775808到9223372036854775807的整数。
  data.[N].master.lastUpdateTime
    string    **参数解释：**
    
    最后更新时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.modifier
    string    **参数解释：**
    
    更新者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.rdmDeleteFlag
    integer    **参数解释：**
    
    软删除标识。
    
    **取值范围：**
    
    - 0：表示未删除。
    - 1：表示已删除。
  data.[N].master.rdmExtensionType
    string    **参数解释：**
    
    扩展类型。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.rdmVersion
    integer    **参数解释：**
    
    系统版本。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.tenant.className
    string    **参数解释：**
    
    租户对象的类名。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.tenant.code
    string    **参数解释：**
    
    租户编码，用于多租户场景下的租户唯一标识。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.tenant.createTime
    string    **参数解释：**
    
    租户对象的创建时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.tenant.creator
    string    **参数解释：**
    
    租户对象的创建者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.tenant.dataSource
    string    **参数解释：**
    
    租户使用的数据源名称，用于多租户数据隔离。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.tenant.description
    string    **参数解释：**
    
    租户描述信息。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.tenant.disableFlag
    boolean    **参数解释：**
    
    租户失效标识，用于标识租户是否已失效。 
    
    **取值范围：**
    
    - true：失效。 
    - false：未失效（默认）。
  data.[N].master.tenant.id
    string    **参数解释：**
    
    租户的唯一标识。 
    
    **取值范围：**
    
    -9223372036854775808到9223372036854775807的整数。
  data.[N].master.tenant.kiaguid
    string    **参数解释：**
    
    租户KIA密级。 
    
    **取值范围：**
    
    不涉及。
  data.[N].master.tenant.lastUpdateTime
    string    **参数解释：**
    
    租户的最后更新时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.tenant.modifier
    string    **参数解释：**
    
    租户的更新者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.tenant.name
    string    **参数解释：**
    
    租户中文名称。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.tenant.nameEn
    string    **参数解释：**
    
    租户英文名称。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.tenant.rdmDeleteFlag
    integer    **参数解释：**
    
    软删除标识。
    
    **取值范围：**
    
    - 0：表示未删除。
    - 1：表示已删除。
  data.[N].master.tenant.rdmExtensionType
    string    **参数解释：**
    
    租户扩展类型。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.tenant.rdmVersion
    integer    **参数解释：**
    
    租户对象的系统版本号。
    
    **取值范围：**
    
    不涉及。
  data.[N].master.tenant.securityLevel
    string    **参数解释：**
    
    租户安全密级，用于标识租户信息的安全等级。
    
    **取值范围：**
    
    - internal：内部公开。
    - secret：秘密。
    - confidential：机密。
    - top_secret：绝密。
  data.[N].branch.id
    string    **参数解释：**
    
    唯一标识。
    
    **取值范围：**
    
    -9223372036854775808到9223372036854775807的整数。
  data.[N].branch.className
    string    **参数解释：**
    
    类名。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.createTime
    string    **参数解释：**
    
    创建时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.creator
    string    **参数解释：**
    
    创建者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.lastUpdateTime
    string    **参数解释：**
    
    最后更新时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.modifier
    string    **参数解释：**
    
    更新者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.rdmDeleteFlag
    integer    **参数解释：**
    
    软删除标识。
    
    **取值范围：**
    
    - 0：表示未删除。
    - 1：表示已删除。
  data.[N].branch.rdmExtensionType
    string    **参数解释：**
    
    扩展类型。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.rdmVersion
    integer    **参数解释：**
    
    系统版本。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.tenant.className
    string    **参数解释：**
    
    租户对象的类名。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.tenant.code
    string    **参数解释：**
    
    租户编码，用于多租户场景下的租户唯一标识。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.tenant.createTime
    string    **参数解释：**
    
    租户对象的创建时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.tenant.creator
    string    **参数解释：**
    
    租户对象的创建者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.tenant.dataSource
    string    **参数解释：**
    
    租户使用的数据源名称，用于多租户数据隔离。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.tenant.description
    string    **参数解释：**
    
    租户描述信息。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.tenant.disableFlag
    boolean    **参数解释：**
    
    租户失效标识，用于标识租户是否已失效。 
    
    **取值范围：**
    
    - true：失效。 
    - false：未失效（默认）。
  data.[N].branch.tenant.id
    string    **参数解释：**
    
    租户的唯一标识。 
    
    **取值范围：**
    
    -9223372036854775808到9223372036854775807的整数。
  data.[N].branch.tenant.kiaguid
    string    **参数解释：**
    
    租户KIA密级。 
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.tenant.lastUpdateTime
    string    **参数解释：**
    
    租户的最后更新时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.tenant.modifier
    string    **参数解释：**
    
    租户的更新者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.tenant.name
    string    **参数解释：**
    
    租户中文名称。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.tenant.nameEn
    string    **参数解释：**
    
    租户英文名称。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.tenant.rdmDeleteFlag
    integer    **参数解释：**
    
    软删除标识。
    
    **取值范围：**
    
    - 0：表示未删除。
    - 1：表示已删除。
  data.[N].branch.tenant.rdmExtensionType
    string    **参数解释：**
    
    租户扩展类型。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.tenant.rdmVersion
    integer    **参数解释：**
    
    租户对象的系统版本号。
    
    **取值范围：**
    
    不涉及。
  data.[N].branch.tenant.securityLevel
    string    **参数解释：**
    
    租户安全密级，用于标识租户信息的安全等级。
    
    **取值范围：**
    
    - internal：内部公开。
    - secret：秘密。
    - confidential：机密。
    - top_secret：绝密。
  data.[N].branch.version
    string    **参数解释：**
    
    版本号。
    
    **取值范围：**
    
    不涉及。
  data.[N].item.className
    string    **参数解释：**
    
    类名。
    
    **取值范围：**
    
    不涉及。
  data.[N].item.createTime
    string    **参数解释：**
    
    创建时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].item.creator
    string    **参数解释：**
    
    创建者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].item.id
    string    **参数解释：**
    
    唯一标识。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    -9223372036854775808到9223372036854775807的整数。
  data.[N].item.rdmDeleteFlag
    integer    **参数解释：**
    
    软删除标识。
    
    **取值范围：**
    
    - 0：表示未删除。
    - 1：表示已删除。
  data.[N].item.rdmExtensionType
    string    **参数解释：**
    
    扩展类型。
    
    **取值范围：**
    
    不涉及。
  data.[N].item.rdmVersion
    integer    **参数解释：**
    
    系统版本。
    
    **取值范围：**
    
    不涉及。
  data.[N].item.modifier
    string    **参数解释：**
    
    更新者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].item.lastUpdateTime
    string    **参数解释：**
    
    最后更新时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].item.tenant.className
    string    **参数解释：**
    
    租户对象的类名。
    
    **取值范围：**
    
    不涉及。
  data.[N].item.tenant.code
    string    **参数解释：**
    
    租户编码，用于多租户场景下的租户唯一标识。
    
    **取值范围：**
    
    不涉及。
  data.[N].item.tenant.createTime
    string    **参数解释：**
    
    租户对象的创建时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].item.tenant.creator
    string    **参数解释：**
    
    租户对象的创建者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].item.tenant.dataSource
    string    **参数解释：**
    
    租户使用的数据源名称，用于多租户数据隔离。
    
    **取值范围：**
    
    不涉及。
  data.[N].item.tenant.description
    string    **参数解释：**
    
    租户描述信息。
    
    **取值范围：**
    
    不涉及。
  data.[N].item.tenant.disableFlag
    boolean    **参数解释：**
    
    租户失效标识，用于标识租户是否已失效。 
    
    **取值范围：**
    
    - true：失效。 
    - false：未失效（默认）。
  data.[N].item.tenant.id
    string    **参数解释：**
    
    租户的唯一标识。 
    
    **取值范围：**
    
    -9223372036854775808到9223372036854775807的整数。
  data.[N].item.tenant.kiaguid
    string    **参数解释：**
    
    租户KIA密级。 
    
    **取值范围：**
    
    不涉及。
  data.[N].item.tenant.lastUpdateTime
    string    **参数解释：**
    
    租户的最后更新时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].item.tenant.modifier
    string    **参数解释：**
    
    租户的更新者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].item.tenant.name
    string    **参数解释：**
    
    租户中文名称。
    
    **取值范围：**
    
    不涉及。
  data.[N].item.tenant.nameEn
    string    **参数解释：**
    
    租户英文名称。
    
    **取值范围：**
    
    不涉及。
  data.[N].item.tenant.rdmDeleteFlag
    integer    **参数解释：**
    
    软删除标识。
    
    **取值范围：**
    
    - 0：表示未删除。
    - 1：表示已删除。
  data.[N].item.tenant.rdmExtensionType
    string    **参数解释：**
    
    租户扩展类型。
    
    **取值范围：**
    
    不涉及。
  data.[N].item.tenant.rdmVersion
    integer    **参数解释：**
    
    租户对象的系统版本号。
    
    **取值范围：**
    
    不涉及。
  data.[N].item.tenant.securityLevel
    string    **参数解释：**
    
    租户安全密级，用于标识租户信息的安全等级。
    
    **取值范围：**
    
    - internal：内部公开。
    - secret：秘密。
    - confidential：机密。
    - top_secret：绝密。
  data.[N].tenant.className
    string    **参数解释：**
    
    租户对象的类名。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.code
    string    **参数解释：**
    
    租户编码，用于多租户场景下的租户唯一标识。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.createTime
    string    **参数解释：**
    
    租户对象的创建时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.creator
    string    **参数解释：**
    
    租户对象的创建者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.dataSource
    string    **参数解释：**
    
    租户使用的数据源名称，用于多租户数据隔离。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.description
    string    **参数解释：**
    
    租户描述信息。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.disableFlag
    boolean    **参数解释：**
    
    租户失效标识，用于标识租户是否已失效。 
    
    **取值范围：**
    
    - true：失效。 
    - false：未失效（默认）。
  data.[N].tenant.id
    string    **参数解释：**
    
    租户的唯一标识。 
    
    **取值范围：**
    
    -9223372036854775808到9223372036854775807的整数。
  data.[N].tenant.kiaguid
    string    **参数解释：**
    
    租户KIA密级。 
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.lastUpdateTime
    string    **参数解释：**
    
    租户的最后更新时间。使用UTC+0时间格式，格式为yyyy-MM-ddTHH:mm:ss.SSSZ。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.modifier
    string    **参数解释：**
    
    租户的更新者账号。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.name
    string    **参数解释：**
    
    租户中文名称。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.nameEn
    string    **参数解释：**
    
    租户英文名称。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.rdmDeleteFlag
    integer    **参数解释：**
    
    软删除标识。
    
    **取值范围：**
    
    - 0：表示未删除。
    - 1：表示已删除。
  data.[N].tenant.rdmExtensionType
    string    **参数解释：**
    
    租户扩展类型。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.rdmVersion
    integer    **参数解释：**
    
    租户对象的系统版本号。
    
    **取值范围：**
    
    不涉及。
  data.[N].tenant.securityLevel
    string    **参数解释：**
    
    租户安全密级，用于标识租户信息的安全等级。
    
    **取值范围：**
    
    - internal：内部公开。
    - secret：秘密。
    - confidential：机密。
    - top_secret：绝密。
  errors.[N]
    array<string>    **参数解释：**
    
    异常信息，当请求失败时返回具体的错误描述。
    
    **取值范围：**
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"result\": \"SUCCESS\",\n  \"data\": [\n    {\n      \"id\": \"610123340111159296\",\n      \"creator\": \"test1\",\n      \"modifier\": \"test1\",\n      \"createTime\": 2024-02-19T06:38:10.406+0000,\n      \"lastUpdateTime\": 2024-02-19T06:56:43.319+0000,\n      \"rdmVersion\": 1,\n      \"rdmDeleteFlag\": 0,\n      \"rdmExtensionType\": \"MultiViewModel\",\n      \"tenant\": {\n        \"id\": \"-1\",\n        \"creator\": \"xdmAdmin\",\n        \"modifier\": \"xdmAdmin\",\n        \"createTime\": 2023-12-01T01:25:21.000+0000,\n        \"lastUpdateTime\": 2023-12-01T01:25:21.000+0000,\n        \"rdmVersion\": 1,\n        \"rdmDeleteFlag\": 0,\n        \"rdmExtensionType\": \"Tenant\",\n        \"tenant\": null,\n        \"className\": \"Tenant\",\n        \"name\": \"basicTenant\",\n        \"description\": \"默认租户\",\n        \"kiaguid\": null,\n        \"securityLevel\": \"internal\",\n        \"nameEn\": null,\n        \"code\": \"basicTenant\",\n        \"disableFlag\": false,\n        \"dataSource\": \"DefaultDataSource\"\n      },\n      \"className\": \"MultiViewModel\",\n      \"name\": \"多视图管理\",\n      \"description\": \"多视图管理\",\n      \"kiaguid\": \"18409de0386546f8af4bb6c1dc5cf50f\",\n      \"securityLevel\": \"internal\",\n      \"master\": {\n        \"id\": \"2\",\n        \"creator\": \"test1\",\n        \"modifier\": \"test1\",\n        \"createTime\": 2024-02-19T06:38:10.419+0000,\n        \"lastUpdateTime\": 2024-02-19T06:56:43.319+0000,\n        \"rdmVersion\": 1,\n        \"rdmDeleteFlag\": 0,\n        \"rdmExtensionType\": \"MultiViewModelMaster\",\n        \"tenant\": {\n          \"id\": \"-1\",\n          \"creator\": \"xdmAdmin\",\n          \"modifier\": \"xdmAdmin\",\n          \"createTime\": 2023-12-01T01:25:21.000+0000,\n          \"lastUpdateTime\": 2023-12-01T01:25:21.000+0000,\n          \"rdmVersion\": 1,\n          \"rdmDeleteFlag\": 0,\n          \"rdmExtensionType\": \"Tenant\",\n          \"tenant\": null,\n          \"className\": \"Tenant\",\n          \"name\": \"basicTenant\",\n          \"description\": \"默认租户\",\n          \"kiaguid\": null,\n          \"securityLevel\": \"internal\",\n          \"nameEn\": null,\n          \"code\": \"basicTenant\",\n          \"disableFlag\": false,\n          \"dataSource\": \"DefaultDataSource\"\n        },\n        \"className\": \"MultiViewModelMaster\"\n      },\n      \"branch\": {\n        \"id\": \"601060080799981568\",\n        \"creator\": \"test1\",\n        \"modifier\": \"test1\",\n        \"createTime\": 2024-02-19T06:38:10.464+0000,\n        \"lastUpdateTime\": 2024-02-19T06:56:43.319+0000,\n        \"rdmVersion\": 1,\n        \"rdmDeleteFlag\": 0,\n        \"rdmExtensionType\": \"MultiViewModelBranch\",\n        \"tenant\": {\n          \"id\": \"-1\",\n          \"creator\": \"xdmAdmin\",\n          \"modifier\": \"xdmAdmin\",\n          \"createTime\": 2023-12-01T01:25:21.000+0000,\n          \"lastUpdateTime\": 2023-12-01T01:25:21.000+0000,\n          \"rdmVersion\": 1,\n          \"rdmDeleteFlag\": 0,\n          \"rdmExtensionType\": \"Tenant\",\n          \"tenant\": null,\n          \"className\": \"Tenant\",\n          \"name\": \"basicTenant\",\n          \"description\": \"默认租户\",\n          \"kiaguid\": null,\n          \"securityLevel\": \"internal\",\n          \"nameEn\": null,\n          \"code\": \"basicTenant\",\n          \"disableFlag\": false,\n          \"dataSource\": \"DefaultDataSource\"\n        },\n        \"className\": \"MultiViewModelBranch\",\n        \"version\": \"A\"\n      },\n      \"latest\": true,\n      \"latestIteration\": true,\n      \"versionCode\": 1,\n      \"iteration\": 1,\n      \"version\": \"A\",\n      \"latestVersion\": true,\n      \"workingCopy\": false,\n      \"workingState\": {\n        \"code\": \"CHECKED_IN\",\n        \"cnName\": \"已检入\",\n        \"enName\": \"checked in\",\n        \"alias\": \"CHECKED_IN\"\n      },\n      \"checkOutUserName\": null,\n      \"checkOutTime\": null,\n      \"preVersionId\": \"1\",\n      \"item\": {\n        \"id\": \"1\",\n        \"creator\": \"test1\",\n        \"modifier\": \"test1\",\n        \"createTime\": 2024-02-19T06:38:10.464+0000,\n        \"lastUpdateTime\": 2024-02-19T06:56:43.319+0000,\n        \"rdmVersion\": 1,\n        \"rdmDeleteFlag\": 0,\n        \"rdmExtensionType\": \"MultiViewItem\",\n        \"tenant\": {\n          \"id\": \"-1\",\n          \"creator\": \"xdmAdmin\",\n          \"modifier\": \"xdmAdmin\",\n          \"createTime\": 2023-12-01T01:25:21.000+0000,\n          \"lastUpdateTime\": 2023-12-01T01:25:21.000+0000,\n          \"rdmVersion\": 1,\n          \"rdmDeleteFlag\": 0,\n          \"rdmExtensionType\": \"Tenant\",\n          \"tenant\": null,\n          \"className\": \"Tenant\",\n          \"name\": \"basicTenant\",\n          \"description\": \"默认租户\",\n          \"kiaguid\": null,\n          \"securityLevel\": \"internal\",\n          \"nameEn\": null,\n          \"code\": \"basicTenant\",\n          \"disableFlag\": false,\n          \"dataSource\": \"DefaultDataSource\"\n        },\n        \"className\": \"MultiViewItem\"\n      }\n    }\n  ],\n  \"errors\": []\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
