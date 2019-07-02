var env 			= process.env.NODE_ENV || "development";
var config 			= require(__dirname + "/config/config.json")[env];
var configBase 		= require(__dirname + "/config/config.json");
var gpio = require('rpi-gpio');
var request = require('request');

//var express 		= require( "express" );
//var bodyParser 		= require( "body-parser" );
//var cookieParser 	= require( "cookie-parser" );
//var http 			= require( "http" );
//var https 			= require( "https" );
var jwt 			= require( "jsonwebtoken" );
var async 			= require( "async" );
var moment 			= require( "moment" );
var fs 				= require( "fs" );
var path 			= require( "path" );

