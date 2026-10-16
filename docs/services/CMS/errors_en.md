# CMS (CMS) Error Codes

This file is the model error code table for all operations of the service CMS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| CMS.00010001 |  | The request is invalid. | Enter valid parameters. |
| CMS.00010002 |  | {0} not found. | Enter valid parameters. |
| CMS.00011000 |  | The project {0} for creation quota has reached the upper limit {1}. | Please clear the idle group or contact customer service. |
| CMS.00011001 |  | Create fail because it doesn't exist launch template. | Please use the correct launch template for creation. |
| CMS.00011002 |  | Current status: {0} doesn't allow modification. | Try again later. |
| CMS.00011003 |  | ValidSince or validUtil is invalid. | Enter valid validSince and validUtil. |
| CMS.00011004 |  | OnDemandTargetCapacity or targetCapacity is invalid. | Enter valid onDemandTargetCapacity and targetCapacity. |
| CMS.00011005 |  | Request launch template error. | Please check that the launch template is valid and use the correct launch template. |
| CMS.00011006 |  | Request status does not allow deletion. | Try again later. |
| CMS.00011007 |  | Request launch template version's {0} type must be Integer. | Please enter a valid launch template version. |
| CMS.00011008 |  | Malformed request URL: URL's project_id '{0}' doesn't match Context's project_id '{1}'. | Please enter valid project_id. |
| CMS.00011010 |  | Request template override cannot be empty. | Please enter at least one template override. |
| CMS.00011012 |  | Fail to get domain by project id {0}. | Please use correct project id. |
| CMS.00011012 |  | Fail to get project by domain id {0}. | Please use correct domain id. |
| CMS.00011014 |  | Block device mapping is illegal. | Contact customer service. |
| CMS.00011017 |  | Flavor {0} is not found in availability_zone {1}. | Please enter valid flavor. |
| CMS.00011018 |  | Malformed request URL: URL's domain_id '{0}' doesn't match Context's domain_id '{1}'. | Please enter valid project_id. |
| CMS.00011019 |  | There is no quota for project {0}. | Please apply or expand your quota. |
| CMS.00011024 |  | User id is invalid. | Please bring legal token. |
| CMS.00011026 |  | AutoLaunchGroup {} is incomplete. | Please enter a valid request. |
| CMS.00011027 |  | Capacity Provider's targetCapacityTotal {0} can not be bigger than AutoLaunchGroup's targetCapacity {1}. | Please reduce the targetCapacityTotal of each region, or increase the targetCapacity of the autoLaunchGroup. |
| CMS.00011028 |  | Capacity Provider's OnDemandTargetCapacityTotal {0} can not be bigger than AutoLaunchGroup's onDemandTargetCapacity {1}. | Please reduce the OnDemandTargetCapacityTotal of each region, or increase the onDemandTargetCapacity of the autoLaunchGroup. |
| CMS.00011032 |  | Modification is not supported when group deliver type is request. | Refer to the error code description. |
| CMS.00011033 |  | There are duplicated regions in different region spec of group {0}. | Please check the region spec and enter legal regions. |
| CMS.00011034 |  | FlavorIds and flavorConstraint cannot be null at the same time. | Please enter a valid request. |
| CMS.00011035 |  | Invalid strategy. | Please use a valid strategy. |
| CMS.00011037 |  | Same domain {0} on az {1} found duplicated flavor. | Please use a valid strategy. |
| CMS.00011040 |  | Invalid region. | Please enter a valid region. |

