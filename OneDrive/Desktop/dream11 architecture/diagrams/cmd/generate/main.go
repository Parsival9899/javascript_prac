package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/blushft/go-diagrams/diagram"
	"github.com/blushft/go-diagrams/nodes/aws"
	"github.com/blushft/go-diagrams/nodes/generic"
)

func main() {
	root, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}
	out := root
	if filepath.Base(root) == "generate" {
		out = filepath.Clean(filepath.Join(root, "..", ".."))
	}
	if err := os.Chdir(out); err != nil {
		log.Fatal(err)
	}

	generators := []struct {
		name string
		fn   func() error
	}{
		{"00-full-architecture", renderFullArchitecture},
		{"01-system-containers", renderSystemContainers},
		{"02-contest-inventory-join", renderContestInventory},
		{"03-scoring-leaderboard", renderScoringLeaderboard},
		{"04-wallet-ledger", renderWalletLedger},
	}

	for _, g := range generators {
		fmt.Println("rendering", g.name)
		if err := g.fn(); err != nil {
			log.Fatalf("%s: %v", g.name, err)
		}
	}
	fmt.Println("done — DOT files under go-diagrams/; run render.ps1 for PNGs")
}

// renderFullArchitecture is the single combined HLD: edge + contests + scoring + wallet.
func renderFullArchitecture() error {
	d, err := diagram.New(
		diagram.Filename("00-full-architecture"),
		diagram.Label("Dream11 — Full Architecture (Combined HLD)"),
		diagram.Direction("TB"),
	)
	if err != nil {
		return err
	}

	// --- Actors / edge ---
	client := generic.Device.Mobile(diagram.NodeLabel("Client\nMobile / Web"))
	feed := generic.Blank.Blank(diagram.NodeLabel("Match Feed"))
	pgw := aws.Network.ApiGateway(diagram.NodeLabel("Payment GW"))
	cdn := aws.Network.Cloudfront(diagram.NodeLabel("CDN / Edge"))
	gw := aws.Network.ElasticLoadBalancing(diagram.NodeLabel("API Gateway"))

	// --- Domain services ---
	auth := aws.Compute.Ec2(diagram.NodeLabel("User / Auth"))
	match := aws.Compute.Ec2(diagram.NodeLabel("Match / Lineup"))
	team := aws.Compute.Ec2(diagram.NodeLabel("Team Service"))
	contest := aws.Compute.Ec2(diagram.NodeLabel("Contest Service"))
	cge := aws.Compute.Ec2(diagram.NodeLabel("CGE /\nContest-Gen"))
	fps := aws.Compute.Ec2(diagram.NodeLabel("Fantasy Point"))
	lbapi := aws.Compute.Ec2(diagram.NodeLabel("Leaderboard API"))
	wallet := aws.Compute.Ec2(diagram.NodeLabel("Wallet Service"))

	// --- Contest data plane ---
	voltdb := aws.Database.Rds(diagram.NodeLabel("VoltDB\njoin truth"))
	aero := aws.Database.Elasticache(diagram.NodeLabel("Aerospike\nseeded keys"))
	sparkInv := aws.Analytics.Emr(diagram.NodeLabel("Spark\n(contest cache)"))

	// --- Scoring data plane ---
	kafka := aws.Analytics.ManagedStreamingForKafka(diagram.NodeLabel("Kafka"))
	s3 := aws.Storage.SimpleStorageServiceS3(diagram.NodeLabel("S3\nteams/joins"))
	sparkScore := aws.Analytics.Emr(diagram.NodeLabel("Spark\nscore+salt"))
	cass := aws.Database.Dynamodb(diagram.NodeLabel("Cassandra\nleaderboard"))
	redis := aws.Database.Elasticache(diagram.NodeLabel("Local Redis"))

	// --- Wallet plane ---
	ledger := aws.Database.Rds(diagram.NodeLabel("Ledger DB"))
	outbox := aws.Database.Rds(diagram.NodeLabel("Outbox"))
	bus := aws.Analytics.ManagedStreamingForKafka(diagram.NodeLabel("Events\nKafka/SQS"))

	edge := diagram.NewGroup("edge").Label("1. Edge").Add(client, cdn, gw, feed, pgw)
	domain := diagram.NewGroup("domain").Label("2. Domain Services").Add(
		auth, match, team, contest, cge, fps, lbapi, wallet,
	)
	contestPlane := diagram.NewGroup("contest-plane").Label("3. Contest Inventory & Join").Add(
		voltdb, sparkInv, aero,
	)
	scorePlane := diagram.NewGroup("score-plane").Label("4. Live Scoring & Leaderboard").Add(
		kafka, s3, sparkScore, cass, redis,
	)
	walletPlane := diagram.NewGroup("wallet-plane").Label("5. Wallet & Ledger").Add(
		ledger, outbox, bus,
	)

	d.Group(edge).Group(domain).Group(contestPlane).Group(scorePlane).Group(walletPlane)

	// Edge → gateway → services
	d.Connect(client, cdn, diagram.Forward()).
		Connect(cdn, gw, diagram.Forward()).
		Connect(gw, auth, diagram.Forward()).
		Connect(gw, match, diagram.Forward()).
		Connect(gw, team, diagram.Forward()).
		Connect(gw, contest, diagram.Forward()).
		Connect(gw, lbapi, diagram.Forward()).
		Connect(gw, wallet, diagram.Forward())

	// Contest inventory path
	d.Connect(cge, voltdb, diagram.Forward()).
		Connect(voltdb, sparkInv, diagram.Forward()).
		Connect(sparkInv, aero, diagram.Forward()).
		Connect(aero, contest, diagram.Forward()).
		Connect(contest, voltdb, diagram.Forward()).
		Connect(contest, wallet, diagram.Forward())

	// Scoring path
	d.Connect(feed, fps, diagram.Forward()).
		Connect(fps, kafka, diagram.Forward()).
		Connect(kafka, sparkScore, diagram.Forward()).
		Connect(team, s3, diagram.Forward()).
		Connect(contest, s3, diagram.Forward()).
		Connect(s3, sparkScore, diagram.Forward()).
		Connect(sparkScore, cass, diagram.Forward()).
		Connect(cass, lbapi, diagram.Forward()).
		Connect(redis, lbapi, diagram.Forward())

	// Wallet path
	d.Connect(pgw, wallet, diagram.Forward()).
		Connect(wallet, ledger, diagram.Forward()).
		Connect(wallet, outbox, diagram.Forward()).
		Connect(outbox, bus, diagram.Forward()).
		Connect(sparkScore, bus, diagram.Forward()).
		Connect(bus, wallet, diagram.Forward())

	return d.Render()
}

func renderSystemContainers() error {
	d, err := diagram.New(
		diagram.Filename("01-system-containers"),
		diagram.Label("Dream11 HLD — System Containers"),
		diagram.Direction("TB"),
	)
	if err != nil {
		return err
	}

	client := generic.Device.Mobile(diagram.NodeLabel("Mobile / Web"))
	feed := generic.Blank.Blank(diagram.NodeLabel("Match Feed"))
	pgw := aws.Network.ApiGateway(diagram.NodeLabel("Payment GW"))

	edge := aws.Network.Cloudfront(diagram.NodeLabel("CDN / Edge"))
	api := aws.Network.ElasticLoadBalancing(diagram.NodeLabel("API Gateway"))

	user := aws.Compute.Ec2(diagram.NodeLabel("User / Auth"))
	match := aws.Compute.Ec2(diagram.NodeLabel("Match / Lineup"))
	team := aws.Compute.Ec2(diagram.NodeLabel("Team Service"))
	contest := aws.Compute.Ec2(diagram.NodeLabel("Contest Service"))
	cge := aws.Compute.Ec2(diagram.NodeLabel("CGE / Contest-Gen"))
	fps := aws.Compute.Ec2(diagram.NodeLabel("Fantasy Point"))
	lbapi := aws.Compute.Ec2(diagram.NodeLabel("Leaderboard API"))
	wallet := aws.Compute.Ec2(diagram.NodeLabel("Wallet / Ledger"))

	voltdb := aws.Database.Rds(diagram.NodeLabel("VoltDB"))
	aero := aws.Database.Elasticache(diagram.NodeLabel("Aerospike"))
	kafka := aws.Analytics.ManagedStreamingForKafka(diagram.NodeLabel("Kafka"))
	spark := aws.Analytics.Emr(diagram.NodeLabel("Spark Streaming"))
	s3 := aws.Storage.SimpleStorageServiceS3(diagram.NodeLabel("S3 Dump"))
	cass := aws.Database.Dynamodb(diagram.NodeLabel("Cassandra"))
	redis := aws.Database.Elasticache(diagram.NodeLabel("Local Redis"))
	ledger := aws.Database.Rds(diagram.NodeLabel("Ledger DB"))

	svc := diagram.NewGroup("services").Label("Domain Services").Add(
		user, match, team, contest, cge, fps, lbapi, wallet,
	)
	data := diagram.NewGroup("data").Label("Data / Compute Plane").Add(
		voltdb, aero, kafka, spark, s3, cass, redis, ledger,
	)

	d.Connect(client, edge, diagram.Forward()).
		Connect(edge, api, diagram.Forward()).
		Connect(feed, fps, diagram.Forward()).
		Connect(pgw, wallet, diagram.Forward())

	d.Group(svc).Group(data)

	d.Connect(api, user, diagram.Forward()).
		Connect(api, match, diagram.Forward()).
		Connect(api, team, diagram.Forward()).
		Connect(api, contest, diagram.Forward()).
		Connect(api, lbapi, diagram.Forward()).
		Connect(api, wallet, diagram.Forward())

	d.Connect(cge, voltdb, diagram.Forward()).
		Connect(contest, voltdb, diagram.Forward()).
		Connect(contest, aero, diagram.Forward()).
		Connect(voltdb, spark, diagram.Forward()).
		Connect(spark, aero, diagram.Forward()).
		Connect(fps, kafka, diagram.Forward()).
		Connect(kafka, spark, diagram.Forward()).
		Connect(team, s3, diagram.Forward()).
		Connect(contest, s3, diagram.Forward()).
		Connect(s3, spark, diagram.Forward()).
		Connect(spark, cass, diagram.Forward()).
		Connect(cass, lbapi, diagram.Forward()).
		Connect(redis, lbapi, diagram.Forward()).
		Connect(wallet, ledger, diagram.Forward()).
		Connect(contest, wallet, diagram.Forward())

	return d.Render()
}

func renderContestInventory() error {
	d, err := diagram.New(
		diagram.Filename("02-contest-inventory-join"),
		diagram.Label("Dream11 HLD — Contest Inventory & Join"),
		diagram.Direction("LR"),
	)
	if err != nil {
		return err
	}

	cge := aws.Compute.Ec2(diagram.NodeLabel("CGE"))
	cgen := aws.Compute.Ec2(diagram.NodeLabel("Contest-Gen"))
	voltdb := aws.Database.Rds(diagram.NodeLabel("VoltDB\n(join truth)"))
	spark := aws.Analytics.Emr(diagram.NodeLabel("Spark\nStreaming"))
	aero := aws.Database.Elasticache(diagram.NodeLabel("Aerospike\n(seeded keys)"))
	contest := aws.Compute.Ec2(diagram.NodeLabel("Contest API"))
	wallet := aws.Compute.Ec2(diagram.NodeLabel("Wallet Hold"))
	client := generic.Device.Mobile(diagram.NodeLabel("Client"))

	inv := diagram.NewGroup("inventory").Label("Inventory Pipeline").Add(cge, cgen, voltdb, spark, aero)
	join := diagram.NewGroup("join").Label("Join Path").Add(client, contest, wallet)

	d.Group(inv).Group(join)

	d.Connect(cge, cgen, diagram.Forward()).
		Connect(cgen, voltdb, diagram.Forward()).
		Connect(voltdb, spark, diagram.Forward()).
		Connect(spark, aero, diagram.Forward()).
		Connect(aero, contest, diagram.Forward()).
		Connect(client, contest, diagram.Forward()).
		Connect(contest, wallet, diagram.Forward()).
		Connect(contest, voltdb, diagram.Forward())

	return d.Render()
}

func renderScoringLeaderboard() error {
	d, err := diagram.New(
		diagram.Filename("03-scoring-leaderboard"),
		diagram.Label("Dream11 HLD — Scoring & Leaderboard"),
		diagram.Direction("LR"),
	)
	if err != nil {
		return err
	}

	feed := generic.Blank.Blank(diagram.NodeLabel("Match Feed"))
	fps := aws.Compute.Ec2(diagram.NodeLabel("Fantasy Point"))
	kafka := aws.Analytics.ManagedStreamingForKafka(diagram.NodeLabel("Kafka"))
	s3 := aws.Storage.SimpleStorageServiceS3(diagram.NodeLabel("S3 Teams/\nContests"))
	spark := aws.Analytics.Emr(diagram.NodeLabel("Spark\n(+ salting)"))
	cass := aws.Database.Dynamodb(diagram.NodeLabel("Cassandra"))
	redis := aws.Database.Elasticache(diagram.NodeLabel("Local Redis"))
	lbapi := aws.Compute.Ec2(diagram.NodeLabel("Leaderboard API"))
	client := generic.Device.Mobile(diagram.NodeLabel("Client"))

	compute := diagram.NewGroup("compute").Label("Score & Rank").Add(feed, fps, kafka, s3, spark)
	serve := diagram.NewGroup("serve").Label("Serve Path").Add(cass, redis, lbapi, client)

	d.Group(compute).Group(serve)

	d.Connect(feed, fps, diagram.Forward()).
		Connect(fps, kafka, diagram.Forward()).
		Connect(kafka, spark, diagram.Forward()).
		Connect(s3, spark, diagram.Forward()).
		Connect(spark, cass, diagram.Forward()).
		Connect(cass, lbapi, diagram.Forward()).
		Connect(redis, lbapi, diagram.Forward()).
		Connect(lbapi, client, diagram.Forward())

	return d.Render()
}

func renderWalletLedger() error {
	d, err := diagram.New(
		diagram.Filename("04-wallet-ledger"),
		diagram.Label("Dream11 HLD — Wallet & Ledger"),
		diagram.Direction("TB"),
	)
	if err != nil {
		return err
	}

	client := generic.Device.Mobile(diagram.NodeLabel("Client"))
	contest := aws.Compute.Ec2(diagram.NodeLabel("Contest Service"))
	wallet := aws.Compute.Ec2(diagram.NodeLabel("Wallet Service"))
	ledger := aws.Database.Rds(diagram.NodeLabel("Ledger DB"))
	outbox := aws.Database.Rds(diagram.NodeLabel("Outbox"))
	pgw := aws.Network.ApiGateway(diagram.NodeLabel("Payment GW"))
	settle := aws.Compute.Ec2(diagram.NodeLabel("Settlement\nConsumer"))
	kafka := aws.Analytics.ManagedStreamingForKafka(diagram.NodeLabel("Kafka / SQS"))

	core := diagram.NewGroup("wallet-core").Label("Wallet Core").Add(wallet, ledger, outbox)
	ext := diagram.NewGroup("external").Label("External").Add(pgw, settle, kafka)

	d.Group(core).Group(ext)

	d.Connect(client, contest, diagram.Forward()).
		Connect(contest, wallet, diagram.Forward()).
		Connect(client, wallet, diagram.Forward()).
		Connect(wallet, ledger, diagram.Forward()).
		Connect(wallet, outbox, diagram.Forward()).
		Connect(outbox, kafka, diagram.Forward()).
		Connect(pgw, wallet, diagram.Forward()).
		Connect(settle, wallet, diagram.Forward()).
		Connect(kafka, settle, diagram.Forward())

	return d.Render()
}
