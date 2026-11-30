package handler

import "github.com/modelcontextprotocol/go-sdk/mcp"

func Register(s *mcp.Server, h *Handler) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "comment_to_asset",
		Description: "Add a comment to an asset in Re:Earth CMS",
	}, h.CommentToAsset)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "comment_to_item",
		Description: "Add a comment to an item in Re:Earth CMS",
	}, h.CommentToItem)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "copy_model",
		Description: "Copy an existing model in Re:Earth CMS",
	}, h.CopyModel)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "create_asset",
		Description: "Create a new asset from a URL in Re:Earth CMS",
	}, h.CreateAsset)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "create_field",
		Description: "Create a new field in a schema",
	}, h.CreateField)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "create_group",
		Description: "Create a new group in Re:Earth CMS",
	}, h.CreateGroup)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "create_item",
		Description: "Create a new item in Re:Earth CMS",
	}, h.CreateItem)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "create_model",
		Description: "Create a new model in Re:Earth CMS",
	}, h.CreateModel)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "delete_asset",
		Description: "Delete an asset from Re:Earth CMS",
	}, h.DeleteAsset)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "delete_asset_comment",
		Description: "Delete a comment from an asset in Re:Earth CMS",
	}, h.DeleteAssetComment)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "delete_field",
		Description: "Delete a field from a schema",
	}, h.DeleteField)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "delete_group",
		Description: "Delete a group from Re:Earth CMS",
	}, h.DeleteGroup)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "delete_item",
		Description: "Delete an item from Re:Earth CMS",
	}, h.DeleteItem)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "delete_item_comment",
		Description: "Delete a comment from an item in Re:Earth CMS",
	}, h.DeleteItemComment)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "delete_model",
		Description: "Delete a model from Re:Earth CMS",
	}, h.DeleteModel)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_asset",
		Description: "Get a specific asset by ID from Re:Earth CMS",
	}, h.GetAsset)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_group",
		Description: "Get a specific group by ID from Re:Earth CMS",
	}, h.GetGroup)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_item",
		Description: "Get a specific item by ID from Re:Earth CMS",
	}, h.GetItem)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_items_as_csv",
		Description: "Export items as CSV from Re:Earth CMS",
	}, h.GetItemsAsCSV)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_items_as_geojson",
		Description: "Export items as GeoJSON from Re:Earth CMS",
	}, h.GetItemsAsGeoJSON)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_model",
		Description: "Get a specific model by ID from Re:Earth CMS",
	}, h.GetModel)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_model_metadata_schema",
		Description: "Get the metadata schema for a model",
	}, h.GetModelMetadataSchema)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_model_schema",
		Description: "Get the JSON schema for a model",
	}, h.GetModelSchema)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_project",
		Description: "Get a project by ID from Re:Earth CMS",
	}, h.GetProject)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_asset_comments",
		Description: "List comments on an asset in Re:Earth CMS",
	}, h.ListAssetComments)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_assets",
		Description: "List assets in a Re:Earth CMS project",
	}, h.ListAssets)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_groups",
		Description: "List all groups in a Re:Earth CMS project",
	}, h.ListGroups)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_item_comments",
		Description: "List comments on an item in Re:Earth CMS",
	}, h.ListItemComments)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_items",
		Description: "List items in a Re:Earth CMS project model",
	}, h.ListItems)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_models",
		Description: "List all models in a Re:Earth CMS project",
	}, h.ListModels)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_projects",
		Description: "List all projects in a workspace",
	}, h.ListProjects)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "publish_asset",
		Description: "Publish an asset in Re:Earth CMS",
	}, h.PublishAsset)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "publish_item",
		Description: "Publish an item in Re:Earth CMS",
	}, h.PublishItem)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "unpublish_asset",
		Description: "Unpublish an asset in Re:Earth CMS",
	}, h.UnpublishAsset)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "update_asset_comment",
		Description: "Update a comment on an asset in Re:Earth CMS",
	}, h.UpdateAssetComment)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "update_field",
		Description: "Update an existing field in a schema",
	}, h.UpdateField)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "update_group",
		Description: "Update an existing group in Re:Earth CMS",
	}, h.UpdateGroup)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "update_item",
		Description: "Update an existing item in Re:Earth CMS",
	}, h.UpdateItem)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "update_item_comment",
		Description: "Update a comment on an item in Re:Earth CMS",
	}, h.UpdateItemComment)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "update_model",
		Description: "Update an existing model in Re:Earth CMS",
	}, h.UpdateModel)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "update_project",
		Description: "Update a project in Re:Earth CMS",
	}, h.UpdateProject)
}
